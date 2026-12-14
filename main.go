package main

import (
	"log"
	"net/http"
)

const port = ":8080"

func noCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

func main() {
	// read all levels and exercises ONCE, when the server starts
	var err error
	levels, err = loadLevels("data/levels.json")
	if err != nil {
		log.Fatal("could not load levels: ", err)
	}

	static := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	http.Handle("/static/", noCache(static))
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/exercises", exercisesHandler)

	log.Printf("Server running on http://localhost%s", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
