package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var solutions = map[string]string{}

func TestMain(m *testing.M) {
	loadConfig()
	config.Sandbox = ""
	config.RequireLogin = false
	config.InviteCode = ""
	running = make(chan struct{}, 4)

	var err error
	if goTrack.Levels, err = loadLevels("data/levels.json"); err != nil {
		log.Fatal(err)
	}
	if jsTrack.Levels, err = loadLevels("data/js.json"); err != nil {
		log.Fatal(err)
	}
	for _, path := range []string{"data/levels.json", "data/js.json"} {
		if err := loadSolutions(path); err != nil {
			log.Fatal(err)
		}
	}

	dir, err := os.MkdirTemp("", "exitzero-test-")
	if err != nil {
		log.Fatal(err)
	}
	if err := openDB(filepath.Join(dir, "test.db")); err != nil {
		log.Fatal(err)
	}
	code := m.Run()
	db.Close()
	os.RemoveAll(dir)
	os.Exit(code)
}

func loadSolutions(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var file struct {
		Levels []struct {
			Exercises []struct {
				Name     string `json:"name"`
				Solution string `json:"solution"`
			} `json:"exercises"`
		} `json:"levels"`
	}
	if err := json.Unmarshal(content, &file); err != nil {
		return err
	}
	for _, level := range file.Levels {
		for _, ex := range level.Exercises {
			solutions[ex.Name] = ex.Solution
		}
	}
	return nil
}

func exercise(t *testing.T, name string) Exercise {
	t.Helper()
	ex, ok := findExercise(name)
	if !ok {
		t.Fatalf("no exercise called %s", name)
	}
	return ex
}

func needNode(t *testing.T, ex Exercise) {
	t.Helper()
	if ex.Lang() != "js" {
		return
	}
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
}

func send(handler http.Handler, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	switch {
	case strings.HasPrefix(body, "{"):
		req.Header.Set("Content-Type", "application/json")
	case body != "":
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func form(pairs ...string) string {
	values := url.Values{}
	for i := 0; i+1 < len(pairs); i += 2 {
		values.Set(pairs[i], pairs[i+1])
	}
	return values.Encode()
}

func runBody(name, code string) string {
	body, _ := json.Marshal(runRequest{Name: name, Code: code})
	return string(body)
}

func sessionOf(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookie && c.Value != "" {
			return c
		}
	}
	t.Fatalf("no session cookie, status %d", rec.Code)
	return nil
}

func signup(t *testing.T, name string) *http.Cookie {
	t.Helper()
	rec := send(routes(), "POST", "/signup", form("username", name, "password", "password123"))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("signup %s: status %d", name, rec.Code)
	}
	return sessionOf(t, rec)
}
