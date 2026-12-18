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
	levels, err = loadLevels("data/levels.json")
	if err != nil {
		log.Fatal("could not load levels: ", err)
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

	static := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	http.Handle("/static/", noCache(static))
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/exercises", exercisesHandler)
	http.HandleFunc("GET /level/{n}", levelHandler)
	http.HandleFunc("POST /run", runHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/signup", signupHandler)
	http.HandleFunc("POST /logout", logoutHandler)
	http.HandleFunc("GET /api/progress", progressHandler)
	http.HandleFunc("GET /exam", examHandler)
	http.HandleFunc("POST /exam/start", examStartHandler)
	http.HandleFunc("POST /exam/stop", examStopHandler)
	http.HandleFunc("POST /exam/submit", examSubmitHandler)
	http.HandleFunc("POST /api/code", codeHandler)

	log.Printf("Server running on http://localhost%s", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
