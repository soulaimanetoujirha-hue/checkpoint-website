package main

import (
	"html/template"
	"log"
	"net/http"
)

type homeData struct {
	Solved int
	Total  int
	Reach  int
	Level  int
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

	data := homeData{
		Solved: 10,
		Total:  64,
		Reach:  2,
		Level:  10,
	}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Println("Error executing template:", err)
	}
}

type exercisesData struct {
	Levels []Level
}

// levels holds every level from data/levels.json. It is filled once in main().
var levels []Level

// demoSolved is fake progress until students can sign up: level number -> exercises solved.
var demoSolved = map[int]int{0: 5, 1: 4, 2: 7, 3: 3, 4: 1}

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
	// a copy of the levels, so the fake progress never changes the shared list
	pageLevels := make([]Level, len(levels))
	copy(pageLevels, levels)
	for i := range pageLevels {
		pageLevels[i].Solved = demoSolved[pageLevels[i].Number]
	}
	data := exercisesData{Levels: pageLevels}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Println("Error executing template:", err)
	}
}
