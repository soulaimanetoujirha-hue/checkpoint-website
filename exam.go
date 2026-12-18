package main

import (
	"encoding/json"
	"fmt"
	"html/template"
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
	Finished bool
}

type examData struct {
	User     string
	Exam     exam
	Active   bool
	Current  Exercise
	History  []exam
	Duration string
	Levels   int
	MaxScore int
}

type examResponse struct {
	runResponse
	ExamPassed   bool `json:"examPassed"`
	ExamFinished bool `json:"examFinished"`
	Score        int  `json:"score"`
}

func pickExercise(level int) string {
	list := levels[level-1].Exercises
	return list[rand.IntN(len(list))].Name
}

func activeExam(userID int64) (exam, bool) {
	var e exam
	err := db.QueryRow(`SELECT id, started, ends, level, exercise, score, tries FROM exams
		WHERE user_id = ? AND finished = 0 ORDER BY id DESC LIMIT 1`, userID).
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

func examHistory(userID int64) []exam {
	rows, err := db.Query(`SELECT id, started, ends, level, exercise, score, tries FROM exams
		WHERE user_id = ? AND finished = 1 ORDER BY id DESC LIMIT 10`, userID)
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

func examHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		http.Redirect(w, r, "/login?next=/exam", http.StatusSeeOther)
		return
	}
	data := examData{
		User:     user.Name,
		Duration: examDuration(),
		Levels:   len(levels),
		MaxScore: levels[len(levels)-1].Tier,
	}
	data.Exam, data.Active = activeExam(user.ID)
	if data.Active {
		data.Current, _ = findExercise(data.Exam.Exercise)
	} else {
		data.History = examHistory(user.ID)
	}
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/exam.html")
	if err != nil {
		log.Println("template parse error:", err)
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Println("Error executing template:", err)
	}
}

func examStartHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		http.Redirect(w, r, "/login?next=/exam", http.StatusSeeOther)
		return
	}
	if _, active := activeExam(user.ID); !active {
		now := time.Now()
		ends := now.Add(time.Duration(config.ExamMinutes) * time.Minute)
		if _, err := db.Exec(`INSERT INTO exams (user_id, started, ends, exercise) VALUES (?, ?, ?, ?)`,
			user.ID, now, ends, pickExercise(1)); err != nil {
			log.Println("exam start error:", err)
		}
	}
	http.Redirect(w, r, "/exam", http.StatusSeeOther)
}

func examStopHandler(w http.ResponseWriter, r *http.Request) {
	if user, ok := currentUser(r); ok {
		db.Exec(`UPDATE exams SET finished = 1 WHERE user_id = ? AND finished = 0`, user.ID)
	}
	http.Redirect(w, r, "/exam", http.StatusSeeOther)
}

func examSubmitHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
		return
	}
	e, active := activeExam(user.ID)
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
	switch {
	case resp.ExamPassed && e.Level == len(levels):
		resp.Score = levels[e.Level-1].Tier
		resp.ExamFinished = true
		db.Exec(`UPDATE exams SET score = ?, tries = tries + 1, finished = 1 WHERE id = ?`, resp.Score, e.ID)
	case resp.ExamPassed:
		resp.Score = levels[e.Level-1].Tier
		db.Exec(`UPDATE exams SET score = ?, level = level + 1, exercise = ?, tries = 0 WHERE id = ?`,
			resp.Score, pickExercise(e.Level+1), e.ID)
	default:
		db.Exec(`UPDATE exams SET tries = tries + 1 WHERE id = ?`, e.ID)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func examDuration() string {
	m := config.ExamMinutes
	switch {
	case m%60 == 0 && m == 60:
		return "1 hour"
	case m%60 == 0:
		return fmt.Sprintf("%d hours", m/60)
	default:
		return fmt.Sprintf("%d minutes", m)
	}
}
