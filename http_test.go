package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func TestPages(t *testing.T) {
	mux := routes()
	pages := map[string]string{
		"/":                   "Exit Zero",
		"/start":              "30 exercises",
		"/exercises":          "only1",
		"/js":                 "zoo-race",
		"/level/1":            "only1",
		"/js/level/1":         "even-sum",
		"/js/level/10":        "zoo-race",
		"/login":              "password",
		"/signup":             "password",
		"/static/js/level.js": "highlight",
	}
	for path, want := range pages {
		rec := send(mux, "GET", path, "")
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("GET %s: status %d, want %q in the page", path, rec.Code, want)
		}
	}
	for _, path := range []string{"/level/0", "/level/11", "/js/level/x", "/nothing"} {
		if rec := send(mux, "GET", path, ""); rec.Code != http.StatusNotFound {
			t.Errorf("GET %s: status %d, want 404", path, rec.Code)
		}
	}
	if rec := send(mux, "GET", "/exam", ""); rec.Code != http.StatusSeeOther {
		t.Errorf("GET /exam without login: status %d, want a redirect", rec.Code)
	}
}

func TestAuth(t *testing.T) {
	mux := routes()
	cookie := signup(t, "tester")

	cases := []struct {
		path, body string
		status     int
		want       string
	}{
		{"/signup", form("username", "tester", "password", "password123"), http.StatusBadRequest, "taken"},
		{"/signup", form("username", "x", "password", "password123"), http.StatusBadRequest, "3 to 20"},
		{"/signup", form("username", "shorty", "password", "short"), http.StatusBadRequest, "at least 8"},
		{"/login", form("username", "tester", "password", "wrong-password"), http.StatusUnauthorized, "Wrong username or password"},
		{"/login", form("username", "nobody", "password", "password123"), http.StatusUnauthorized, "Wrong username or password"},
	}
	for _, c := range cases {
		rec := send(mux, "POST", c.path, c.body)
		if rec.Code != c.status || !strings.Contains(rec.Body.String(), c.want) {
			t.Errorf("POST %s %s: status %d, want %d and %q", c.path, c.body, rec.Code, c.status, c.want)
		}
	}

	rec := send(mux, "POST", "/login", form("username", "tester", "password", "password123", "next", "/js"))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/js" {
		t.Fatalf("login: status %d, location %q", rec.Code, rec.Header().Get("Location"))
	}
	second := sessionOf(t, rec)

	rec = send(mux, "GET", "/api/progress", "", cookie)
	if !strings.Contains(rec.Body.String(), `"user":"tester"`) {
		t.Fatalf("progress: %s", rec.Body.String())
	}

	send(mux, "POST", "/logout", "", cookie)
	if rec := send(mux, "GET", "/api/progress", "", cookie); strings.Contains(rec.Body.String(), "tester") {
		t.Errorf("the session still works after logout")
	}
	if rec := send(mux, "GET", "/api/progress", "", second); !strings.Contains(rec.Body.String(), "tester") {
		t.Errorf("logout closed the other session too")
	}
}

func TestInviteCode(t *testing.T) {
	config.InviteCode = "let-me-in"
	defer func() { config.InviteCode = "" }()
	mux := routes()
	if rec := send(mux, "POST", "/signup", form("username", "guest", "password", "password123", "invite", "nope")); rec.Code != http.StatusBadRequest {
		t.Errorf("wrong invite code: status %d", rec.Code)
	}
	if rec := send(mux, "POST", "/signup", form("username", "guest", "password", "password123", "invite", "let-me-in")); rec.Code != http.StatusSeeOther {
		t.Errorf("right invite code: status %d", rec.Code)
	}
}

func TestRunSavesProgress(t *testing.T) {
	ex := exercise(t, "js-factorial")
	needNode(t, ex)
	mux := routes()
	cookie := signup(t, "runner")

	if rec := send(mux, "POST", "/run", runBody("nothing", "")); rec.Code != http.StatusNotFound {
		t.Errorf("unknown exercise: status %d", rec.Code)
	}
	if rec := send(mux, "POST", "/run", "not json"); rec.Code != http.StatusBadRequest {
		t.Errorf("bad body: status %d", rec.Code)
	}

	rec := send(mux, "POST", "/run", runBody(ex.Name, ex.Starter), cookie)
	var res runResponse
	json.Unmarshal(rec.Body.Bytes(), &res)
	if res.Passed == res.Total {
		t.Fatalf("starter: %+v", res)
	}
	rec = send(mux, "POST", "/run", runBody(ex.Name, solutions[ex.Name]), cookie)
	json.Unmarshal(rec.Body.Bytes(), &res)
	if res.Passed != res.Total {
		t.Fatalf("solution: %+v", res)
	}

	var progress progressData
	json.Unmarshal(send(mux, "GET", "/api/progress", "", cookie).Body.Bytes(), &progress)
	if !slices.Contains(progress.Solved, ex.Name) || progress.Code[ex.Name] != solutions[ex.Name] {
		t.Fatalf("progress: %+v", progress)
	}

	config.RequireLogin = true
	defer func() { config.RequireLogin = false }()
	if rec := send(mux, "POST", "/run", runBody(ex.Name, ex.Starter)); rec.Code != http.StatusUnauthorized {
		t.Errorf("run without login: status %d", rec.Code)
	}
}

func TestJSExam(t *testing.T) {
	needNode(t, Exercise{Language: "js"})
	mux := routes()
	cookie := signup(t, "examiner")
	user, _ := currentUser(withCookie(cookie))

	if rec := send(mux, "POST", "/js/exam/start", "", cookie); rec.Code != http.StatusSeeOther {
		t.Fatalf("start: status %d", rec.Code)
	}
	if _, active := activeExam(user.ID, goTrack); active {
		t.Fatalf("the JS exam started a Go exam too")
	}

	e, _ := activeExam(user.ID, jsTrack)
	rec := send(mux, "POST", "/js/exam/submit", runBody(e.Exercise, "function nope() {}"), cookie)
	var res examResponse
	json.Unmarshal(rec.Body.Bytes(), &res)
	if res.ExamPassed {
		t.Fatalf("an empty answer passed: %+v", res)
	}

	for level := 1; level <= len(jsTrack.Levels); level++ {
		e, active := activeExam(user.ID, jsTrack)
		if !active || e.Level != level {
			t.Fatalf("level %d: active %v, exam %+v", level, active, e)
		}
		rec := send(mux, "POST", "/js/exam/submit", runBody(e.Exercise, solutions[e.Exercise]), cookie)
		var res examResponse
		json.Unmarshal(rec.Body.Bytes(), &res)
		if !res.ExamPassed || res.Score != jsTrack.Levels[level-1].Tier {
			t.Fatalf("level %d (%s): %+v", level, e.Exercise, res)
		}
		if res.ExamFinished != (level == len(jsTrack.Levels)) {
			t.Fatalf("level %d: finished = %v", level, res.ExamFinished)
		}
	}

	history := examHistory(user.ID, jsTrack)
	if len(history) != 1 || history[0].Score != 100 {
		t.Fatalf("history: %+v", history)
	}
	if len(examHistory(user.ID, goTrack)) != 0 {
		t.Fatalf("the JS exam shows in the Go history")
	}
}

func withCookie(c *http.Cookie) *http.Request {
	req, _ := http.NewRequest("GET", "/", nil)
	req.AddCookie(c)
	return req
}
