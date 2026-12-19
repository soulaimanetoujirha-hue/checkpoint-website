package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"time"
)

type exam struct {
	ID       int64
	Started  time.Time
	Ends     time.Time
	Level    int
	Exercise string
	Score    int
	Tries    int
}

type examData struct {
	User     string
	Track    *Track
	Exam     exam
	Active   bool
	Current  Exercise
	History  []exam
	Duration string
}

type examResponse struct {
	runResponse
	ExamPassed   bool `json:"examPassed"`
	ExamFinished bool `json:"examFinished"`
	Score        int  `json:"score"`
}

func pickExercise(track *Track, level int) string {
	list := track.Levels[level-1].Exercises
	return list[rand.IntN(len(list))].Name
}

func activeExam(userID int64, track *Track) (exam, bool) {
	var e exam
	err := db.QueryRow(`SELECT id, started, ends, level, exercise, score, tries FROM exams
		WHERE user_id = ? AND track = ? AND finished = 0 ORDER BY id DESC LIMIT 1`, userID, track.ID).
		Scan(&e.ID, &e.Started, &e.Ends, &e.Level, &e.Exercise, &e.Score, &e.Tries)
	if err != nil {
		return e, false
	}
	if time.Now().After(e.Ends) {
		db.Exec(`UPDATE exams SET finished = 1 WHERE id = ?`, e.ID)
		return e, false
	}
	return e, true
}

func examHistory(userID int64, track *Track) []exam {
	rows, err := db.Query(`SELECT id, started, ends, level, exercise, score, tries FROM exams
		WHERE user_id = ? AND track = ? AND finished = 1 ORDER BY id DESC LIMIT 10`, userID, track.ID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var list []exam
	for rows.Next() {
		var e exam
		if rows.Scan(&e.ID, &e.Started, &e.Ends, &e.Level, &e.Exercise, &e.Score, &e.Tries) == nil {
			list = append(list, e)
		}
	}
	return list
}

func examHandler(track *Track) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := currentUser(r)
		if !ok {
			http.Redirect(w, r, "/login?next="+track.ExamURL(), http.StatusSeeOther)
			return
		}
		data := examData{User: user.Name, Track: track, Duration: examDuration()}
		data.Exam, data.Active = activeExam(user.ID, track)
		if data.Active {
			data.Current, _ = findExercise(data.Exam.Exercise)
		} else {
			data.History = examHistory(user.ID, track)
		}
		render(w, "exam", data)
	}
}

func examStartHandler(track *Track) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := currentUser(r)
		if !ok {
			http.Redirect(w, r, "/login?next="+track.ExamURL(), http.StatusSeeOther)
			return
		}
		if _, active := activeExam(user.ID, track); !active {
			now := time.Now()
			ends := now.Add(time.Duration(config.ExamMinutes) * time.Minute)
			if _, err := db.Exec(`INSERT INTO exams (user_id, track, started, ends, exercise) VALUES (?, ?, ?, ?, ?)`,
				user.ID, track.ID, now, ends, pickExercise(track, 1)); err != nil {
				log.Println("exam start error:", err)
			}
		}
		http.Redirect(w, r, track.ExamURL(), http.StatusSeeOther)
	}
}

func examStopHandler(track *Track) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if user, ok := currentUser(r); ok {
			db.Exec(`UPDATE exams SET finished = 1 WHERE user_id = ? AND track = ? AND finished = 0`, user.ID, track.ID)
		}
		http.Redirect(w, r, track.ExamURL(), http.StatusSeeOther)
	}
}

func examSubmitHandler(track *Track) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := currentUser(r)
		if !ok {
			http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
			return
		}
		e, active := activeExam(user.ID, track)
		if !active {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(examResponse{ExamFinished: true, Score: e.Score})
			return
		}
		var req runRequest
		r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "400 Bad Request", http.StatusBadRequest)
			return
		}
		key := clientKey(r, user, true)
		if !runLimits.start(key) {
			http.Error(w, "429 Too Many Requests", http.StatusTooManyRequests)
			return
		}
		defer runLimits.done(key)

		ex, _ := findExercise(e.Exercise)
		resp := examResponse{runResponse: runTests(ex, req.Code), Score: e.Score}
		resp.ExamPassed = resp.Error == "" && resp.Total > 0 && resp.Passed == resp.Total
		last := len(track.Levels)
		switch {
		case resp.ExamPassed && e.Level == last:
			resp.Score = track.Levels[e.Level-1].Tier
			resp.ExamFinished = true
			db.Exec(`UPDATE exams SET score = ?, tries = tries + 1, finished = 1 WHERE id = ?`, resp.Score, e.ID)
		case resp.ExamPassed:
			resp.Score = track.Levels[e.Level-1].Tier
			db.Exec(`UPDATE exams SET score = ?, level = level + 1, exercise = ?, tries = 0 WHERE id = ?`,
				resp.Score, pickExercise(track, e.Level+1), e.ID)
		default:
			db.Exec(`UPDATE exams SET tries = tries + 1 WHERE id = ?`, e.ID)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}

func examDuration() string {
	m := config.ExamMinutes
	switch {
	case m == 60:
		return "1 hour"
	case m%60 == 0:
		return fmt.Sprintf("%d hours", m/60)
	default:
		return fmt.Sprintf("%d minutes", m)
	}
}
