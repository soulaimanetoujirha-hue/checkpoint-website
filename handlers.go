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
	Track  *Track
	Levels []Level
}

func render(w http.ResponseWriter, page string, data any) {
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/"+page+".html")
	if err != nil {
		log.Println("template parse error:", err)
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Println("Error executing template:", err)
	}
}

func levelsHandler(track *Track) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		render(w, "exercises", exercisesData{Track: track, Levels: track.Levels})
	}
}

type levelData struct {
	User    string
	Track   *Track
	Level   Level
	Next    int
	HasNext bool
}

func levelHandler(track *Track) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil || n < 1 || n > len(track.Levels) {
			http.Error(w, "404 Not Found", http.StatusNotFound)
			return
		}
		user, _ := currentUser(r)
		render(w, "level", levelData{
			User:    user.Name,
			Track:   track,
			Level:   track.Levels[n-1],
			Next:    n + 1,
			HasNext: n < len(track.Levels),
		})
	}
}

func totalExercises() int {
	total := 0
	for _, t := range tracks {
		total += t.Total()
	}
	return total
}

func pageHandler(page string, data func(r *http.Request) any) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("templates/layout.html", "templates/"+page+".html")
		if err != nil {
			log.Println("template parse error:", err)
			http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
			return
		}
		if err := tmpl.ExecuteTemplate(w, "layout", data(r)); err != nil {
			log.Println("Error executing template:", err)
		}
	}
}

type startPage struct {
	User string
	Go   *Track
	JS   *Track
}

func startData(r *http.Request) any {
	user, _ := currentUser(r)
	return startPage{User: user.Name, Go: goTrack, JS: jsTrack}
}
