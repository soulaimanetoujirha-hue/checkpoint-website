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

type Level struct {
	Number int
}
type exercisesData struct {
	Levels []Level
}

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
	data := exercisesData{
		Levels: []Level{
			{Number: 1},
			{Number: 2},
			{Number: 3},
			{Number: 4},
			{Number: 5},
			{Number: 6},
			{Number: 7},
			{Number: 8},
			{Number: 9},
			{Number: 10},
		},
	}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Println("Error executing template:", err)
	}
}
