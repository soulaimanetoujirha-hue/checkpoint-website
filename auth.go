package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const sessionCookie = "exitzero_session"
const sessionLength = 30 * 24 * time.Hour

var validUsername = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,20}$`)

type User struct {
	ID   int64
	Name string
}

type authData struct {
	Invite   bool
	Mode     string
	Error    string
	Username string
	Next     string
}

func currentUser(r *http.Request) (User, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return User{}, false
	}
	var user User
	err = db.QueryRow(`SELECT users.id, users.username FROM sessions
		JOIN users ON users.id = sessions.user_id
		WHERE sessions.token = ? AND sessions.expires > ?`, cookie.Value, time.Now()).Scan(&user.ID, &user.Name)
	return user, err == nil
}

func startSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return err
	}
	token := hex.EncodeToString(raw)
	expires := time.Now().Add(sessionLength)
	if _, err := db.Exec(`INSERT INTO sessions (token, user_id, expires) VALUES (?, ?, ?)`, token, userID, expires); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   r.TLS != nil || config.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func safeNext(next string) string {
	if strings.HasPrefix(next, "/") && !strings.HasPrefix(next, "//") {
		return next
	}
	return "/exercises"
}

func renderAuth(w http.ResponseWriter, data authData) {
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/auth.html")
	if err != nil {
		log.Println("template parse error:", err)
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Println("Error executing template:", err)
	}
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	data := authData{Mode: "login", Next: safeNext(r.FormValue("next"))}
	if r.Method != http.MethodPost {
		renderAuth(w, data)
		return
	}
	data.Username = strings.TrimSpace(r.FormValue("username"))
	var id int64
	var hash string
	err := db.QueryRow(`SELECT id, password FROM users WHERE username = ?`, data.Username).Scan(&id, &hash)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(r.FormValue("password"))) != nil {
		data.Error = "Wrong username or password."
		w.WriteHeader(http.StatusUnauthorized)
		renderAuth(w, data)
		return
	}
	if err := startSession(w, r, id); err != nil {
		log.Println("session error:", err)
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, data.Next, http.StatusSeeOther)
}

func signupHandler(w http.ResponseWriter, r *http.Request) {
	data := authData{Mode: "signup", Next: safeNext(r.FormValue("next")), Invite: config.InviteCode != ""}
	if r.Method != http.MethodPost {
		renderAuth(w, data)
		return
	}
	data.Username = strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	switch {
	case data.Invite && subtle.ConstantTimeCompare([]byte(r.FormValue("invite")), []byte(config.InviteCode)) != 1:
		data.Error = "This invite code is not right."
	case !validUsername.MatchString(data.Username):
		data.Error = "Username: 3 to 20 letters, numbers, - or _."
	case len(password) < 8:
		data.Error = "Password: at least 8 characters."
	}
	if data.Error == "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
			return
		}
		res, err := db.Exec(`INSERT INTO users (username, password) VALUES (?, ?)`, data.Username, string(hash))
		if err != nil {
			data.Error = "This username is taken."
		} else {
			id, _ := res.LastInsertId()
			if err := startSession(w, r, id); err != nil {
				http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, data.Next, http.StatusSeeOther)
			return
		}
	}
	w.WriteHeader(http.StatusBadRequest)
	renderAuth(w, data)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		db.Exec(`DELETE FROM sessions WHERE token = ?`, cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func progressHandler(w http.ResponseWriter, r *http.Request) {
	data := progressData{Solved: []string{}, Code: map[string]string{}}
	if user, ok := currentUser(r); ok {
		var err error
		data, err = loadProgress(user.ID)
		if err != nil {
			log.Println("progress error:", err)
			http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
			return
		}
		data.User = user.Name
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func codeHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
		return
	}
	var req runRequest
	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}
	if _, found := findExercise(req.Name); !found {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	if err := saveCode(user.ID, req.Name, req.Code); err != nil {
		log.Println("save error:", err)
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
