package main

import (
	"encoding/json"
	"html/template"
	"os"
)

type Exercise struct {
	Name         string        `json:"name"`
	Kind         string        `json:"kind"`
	Allowed      []string      `json:"allowed"`
	Prints       bool          `json:"prints"`
	Instructions template.HTML `json:"instructions"`
	Main         string        `json:"main"`
	Output       string        `json:"output"`
	Starter      string        `json:"starter"`
	Tests        []Test        `json:"tests"`
}

type Test struct {
	Args     []string `json:"args"`
	Main     string   `json:"main"`
	Expected string   `json:"expected"`
}

func (e Exercise) File() string {
	if e.Kind == "function" {
		return "piscine.go"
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
