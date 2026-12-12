package main

import (
	"encoding/json"
	"os"
)

type Exercise struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Official bool   `json:"official"`
}

type Level struct {
	Number    int        `json:"number"`
	Tier      int        `json:"tier"`
	Exercises []Exercise `json:"exercises"`
	Solved    int        `json:"-"`
}

func (l Level) Percent() int {
	if len(l.Exercises) == 0 {
		return 0
	}
	return l.Solved * 100 / len(l.Exercises)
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
