package main

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id       INTEGER PRIMARY KEY,
	username TEXT NOT NULL UNIQUE,
	password TEXT NOT NULL,
	created  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS sessions (
	token   TEXT PRIMARY KEY,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires TIMESTAMP NOT NULL
);
CREATE TABLE IF NOT EXISTS progress (
	user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	exercise TEXT NOT NULL,
	code     TEXT NOT NULL DEFAULT '',
	solved   INTEGER NOT NULL DEFAULT 0,
	updated  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	PRIMARY KEY (user_id, exercise)
);
CREATE TABLE IF NOT EXISTS exams (
	id       INTEGER PRIMARY KEY,
	user_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	track    TEXT NOT NULL DEFAULT 'go',
	started  TIMESTAMP NOT NULL,
	ends     TIMESTAMP NOT NULL,
	level    INTEGER NOT NULL DEFAULT 1,
	exercise TEXT NOT NULL,
	score    INTEGER NOT NULL DEFAULT 0,
	tries    INTEGER NOT NULL DEFAULT 0,
	finished INTEGER NOT NULL DEFAULT 0
);
`

func openDB(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	var err error
	db, err = sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(schema); err != nil {
		return err
	}
	return addColumn("exams", "track", `TEXT NOT NULL DEFAULT 'go'`)
}

func addColumn(table, column, definition string) error {
	rows, err := db.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	rows.Close()
	_, err = db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + column + ` ` + definition)
	return err
}

func saveCode(userID int64, exercise, code string) error {
	_, err := db.Exec(`INSERT INTO progress (user_id, exercise, code) VALUES (?, ?, ?)
		ON CONFLICT (user_id, exercise) DO UPDATE SET code = excluded.code, updated = CURRENT_TIMESTAMP`,
		userID, exercise, code)
	return err
}

func saveSolved(userID int64, exercise, code string) error {
	_, err := db.Exec(`INSERT INTO progress (user_id, exercise, code, solved) VALUES (?, ?, ?, 1)
		ON CONFLICT (user_id, exercise) DO UPDATE SET code = excluded.code, solved = 1, updated = CURRENT_TIMESTAMP`,
		userID, exercise, code)
	return err
}

type progressData struct {
	User   string            `json:"user"`
	Solved []string          `json:"solved"`
	Code   map[string]string `json:"code"`
}

func loadProgress(userID int64) (progressData, error) {
	data := progressData{Solved: []string{}, Code: map[string]string{}}
	rows, err := db.Query(`SELECT exercise, code, solved FROM progress WHERE user_id = ?`, userID)
	if err != nil {
		return data, err
	}
	defer rows.Close()
	for rows.Next() {
		var name, code string
		var solved bool
		if err := rows.Scan(&name, &code, &solved); err != nil {
			return data, err
		}
		if code != "" {
			data.Code[name] = code
		}
		if solved {
			data.Solved = append(data.Solved, name)
		}
	}
	return data, rows.Err()
}
