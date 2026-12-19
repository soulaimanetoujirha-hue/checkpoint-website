package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"strings"
)

type Exercise struct {
	Name         string        `json:"name"`
	Kind         string        `json:"kind"`
	Language     string        `json:"language"`
	Allowed      []string      `json:"allowed"`
	Prints       bool          `json:"prints"`
	Instructions template.HTML `json:"instructions"`
	Main         string        `json:"main"`
	Output       string        `json:"output"`
	Starter      string        `json:"starter"`
	Setup        string        `json:"setup,omitempty"`
	NoLoops      bool          `json:"noLoops,omitempty"`
	Tests        []Test        `json:"tests"`
}

type Test struct {
	Args     []string `json:"args"`
	Main     string   `json:"main"`
	Expr     string   `json:"expr"`
	Code     string   `json:"code"`
	Expected string   `json:"expected"`
}

func (e Exercise) Lang() string {
	if e.Language == "" {
		return "go"
	}
	return e.Language
}

func (e Exercise) Label() string {
	return strings.TrimPrefix(e.Name, "js-")
}

func (e Exercise) File() string {
	switch {
	case e.Lang() == "js":
		return e.Label() + ".js"
	case e.Kind == "function":
		return "piscine.go"
	default:
		return "main.go"
	}
}

func (e Exercise) MainFile() string {
	if e.Lang() == "js" {
		return "main.js"
	}
	return "main.go"
}

type Level struct {
	Number    int        `json:"number"`
	Tier      int        `json:"tier"`
	Title     string     `json:"title"`
	Line      string     `json:"line"`
	Exercises []Exercise `json:"exercises"`
}

type levelsFile struct {
	Levels []Level `json:"levels"`
}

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

type Track struct {
	ID     string
	Name   string
	Levels []Level
}

var goTrack = &Track{ID: "go", Name: "Go"}
var jsTrack = &Track{ID: "js", Name: "JS"}
var tracks = []*Track{goTrack, jsTrack}

func (t *Track) LevelsURL() string {
	if t.ID == "go" {
		return "/exercises"
	}
	return "/js"
}

func (t *Track) LevelURL(n int) string {
	if t.ID == "go" {
		return fmt.Sprintf("/level/%d", n)
	}
	return fmt.Sprintf("/js/level/%d", n)
}

func (t *Track) LevelPattern() string {
	if t.ID == "go" {
		return "/level/{n}"
	}
	return "/js/level/{n}"
}

func (t *Track) ExamURL() string {
	if t.ID == "go" {
		return "/exam"
	}
	return "/js/exam"
}

func (t *Track) Total() int {
	total := 0
	for _, level := range t.Levels {
		total += len(level.Exercises)
	}
	return total
}

func (t *Track) MaxScore() int {
	return t.Levels[len(t.Levels)-1].Tier
}

func trackByID(id string) *Track {
	for _, t := range tracks {
		if t.ID == id {
			return t
		}
	}
	return goTrack
}

func findExercise(name string) (Exercise, bool) {
	for _, t := range tracks {
		for _, level := range t.Levels {
			for _, ex := range level.Exercises {
				if ex.Name == name {
					return ex, true
				}
			}
		}
	}
	return Exercise{}, false
}
