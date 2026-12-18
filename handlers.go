package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type homeData struct {
	User  string
	Total int
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/home.html")
	if err != nil {
		log.Println("template parse error:", err)
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	user, _ := currentUser(r)
	data := homeData{
		User:  user.Name,
		Total: totalExercises(),
	}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Println("Error executing template:", err)
	}
}

type exercisesData struct {
	Levels []Level
}

var levels []Level

func exercisesHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/exercises" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/exercises.html")
	if err != nil {
		log.Println("template parse error:", err)
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	data := exercisesData{Levels: levels}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Println("Error executing template:", err)
	}
}

type levelData struct {
	User    string
	Level   Level
	Next    int
	HasNext bool
}

func levelHandler(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 1 || n > len(levels) {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/level.html")
	if err != nil {
		log.Println("template parse error:", err)
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	user, _ := currentUser(r)
	data := levelData{
		User:    user.Name,
		Level:   levels[n-1],
		Next:    n + 1,
		HasNext: n < len(levels),
	}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Println("Error executing template:", err)
	}
}

func totalExercises() int {
	total := 0
	for _, level := range levels {
		total += len(level.Exercises)
	}
	return total
}
