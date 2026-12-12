package main

import (
	"encoding/json"
	"os"
)

// Exercise is one checkpoint exercise.
// The `json:"..."` tags tell Go which key in the JSON file fills which field.
type Exercise struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`     // "program" or "function"
	Official bool   `json:"official"` // false = practice version made for this site
}

// Level is one folder on the levels page.
type Level struct {
	Number    int        `json:"number"`
	Tier      int        `json:"tier"`
	Exercises []Exercise `json:"exercises"`
	Solved    int        `json:"-"` // "-" = not in the JSON: it depends on the student
}

// Percent is how much of the level is solved, from 0 to 100.
// A method: it belongs to Level, and a template can call it as {{.Percent}}.
func (l Level) Percent() int {
	if len(l.Exercises) == 0 {
		return 0 // no exercises: avoid dividing by zero
	}
	return l.Solved * 100 / len(l.Exercises) // multiply first, then divide
}

// levelsFile is the shape of data/levels.json: { "levels": [ ... ] }
type levelsFile struct {
	Levels []Level `json:"levels"`
}

// loadLevels reads the JSON file once, when the server starts.
func loadLevels(path string) ([]Level, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file levelsFile
	if err := json.Unmarshal(content, &file); err != nil {
		return nil, err
	}
	return file.Levels, nil
}
