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
	Number    int
	Exercises []Exercise
}
type Exercise struct {
	Name string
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
			{
				Number: 0,
				Exercises: []Exercise{
					{Name: "only1"},
					{Name: "onlya"},
					{Name: "onlyb"},
					{Name: "onlyf"},
					{Name: "onlyz"},
				},
			},
			{
				Number: 1,
				Exercises: []Exercise{
					{Name: "checknumber"},
					{Name: "countalpha"},
					{Name: "countcharacter"},
					{Name: "printif"},
					{Name: "printifnot"},
					{Name: "rectperimeter"},
					{Name: "retainfirsthalf"},
				},
			},
			{
				Number: 2,
				Exercises: []Exercise{
					{Name: "cameltosnakecase"},
					{Name: "countrepeats"},
					{Name: "digitlen"},
					{Name: "firstword"},
					{Name: "fishandchips"},
					{Name: "gcd"},
					{Name: "hashcode"},
					{Name: "lastword"},
					{Name: "longestword"},
					{Name: "repeatalpha"},
					{Name: "searchreplace"},
					{Name: "wordanatomy"},
				},
			},
			{
				Number: 3,
				Exercises: []Exercise{
					{Name: "cleanstr"},
					{Name: "expandstr"},
					{Name: "findprevprime"},
					{Name: "fromto"},
					{Name: "iscapitalized"},
					{Name: "itoa"},
					{Name: "passwordentropy"},
					{Name: "printmemory"},
					{Name: "printrevcomb"},
					{Name: "thirdtimeisacharm"},
					{Name: "weareunique"},
					{Name: "zipstring"},
				},
			},
			{
				Number: 4,
				Exercises: []Exercise{
					{Name: "addprimesum"},
					{Name: "canjump"},
					{Name: "chunk"},
					{Name: "concatalternate"},
					{Name: "concatslice"},
				},
			},
			{Number: 5},
			{Number: 6},
			{Number: 7},
			{Number: 8},
			{Number: 9},
		},
	}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Println("Error executing template:", err)
	}
}
