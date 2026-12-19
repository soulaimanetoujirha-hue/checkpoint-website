package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
)

const port = ":8000"

func noCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "-job" {
		runJob()
		return
	}
	loadConfig()
	running = make(chan struct{}, config.MaxRuns)

	// read all levels and exercises ONCE, when the server starts
	var err error
	if goTrack.Levels, err = loadLevels("data/levels.json"); err != nil {
		log.Fatal("could not load the Go levels: ", err)
	}
	if jsTrack.Levels, err = loadLevels("data/js.json"); err != nil {
		log.Fatal("could not load the JS levels: ", err)
	}

	dbPath := os.Getenv("EXITZERO_DB")
	if dbPath == "" {
		dbPath = "db/exitzero.db"
	}
	if err := openDB(dbPath); err != nil {
		log.Fatal("could not open the database: ", err)
	}
	backupDir := config.BackupDir
	if backupDir == "" {
		backupDir = filepath.Join(filepath.Dir(dbPath), "backups")
	}
	startBackups(backupDir, config.BackupKeep)

	log.Printf("Server running on http://localhost%s", port)
	if err := http.ListenAndServe(port, routes()); err != nil {
		log.Fatal(err)
	}
}

func routes() *http.ServeMux {
	mux := http.NewServeMux()
	static := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	mux.Handle("/static/", noCache(static))
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("GET /start", pageHandler("start", startData))
	for _, t := range tracks {
		mux.HandleFunc("GET "+t.LevelsURL(), levelsHandler(t))
		mux.HandleFunc("GET "+t.LevelPattern(), levelHandler(t))
		mux.HandleFunc("GET "+t.ExamURL(), examHandler(t))
		mux.HandleFunc("POST "+t.ExamURL()+"/start", examStartHandler(t))
		mux.HandleFunc("POST "+t.ExamURL()+"/stop", examStopHandler(t))
		mux.HandleFunc("POST "+t.ExamURL()+"/submit", examSubmitHandler(t))
	}
	mux.HandleFunc("POST /run", runHandler)
	mux.HandleFunc("/login", loginHandler)
	mux.HandleFunc("/signup", signupHandler)
	mux.HandleFunc("POST /logout", logoutHandler)
	mux.HandleFunc("GET /api/progress", progressHandler)
	mux.HandleFunc("POST /api/code", codeHandler)
	return mux
}
