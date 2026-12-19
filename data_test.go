package main

import (
	"strings"
	"testing"
)

func TestTracks(t *testing.T) {
	seen := map[string]bool{}
	for _, track := range tracks {
		if len(track.Levels) != 10 {
			t.Errorf("%s: %d levels, want 10", track.Name, len(track.Levels))
		}
		tier := 0
		for i, level := range track.Levels {
			if level.Number != i+1 {
				t.Errorf("%s: level %d has number %d", track.Name, i+1, level.Number)
			}
			if level.Tier <= tier {
				t.Errorf("%s: level %d tier %d is not above %d", track.Name, level.Number, level.Tier, tier)
			}
			tier = level.Tier
			if level.Title == "" || len(level.Exercises) == 0 {
				t.Errorf("%s: level %d is empty", track.Name, level.Number)
			}
			for _, ex := range level.Exercises {
				if seen[ex.Name] {
					t.Errorf("%s is in two places", ex.Name)
				}
				seen[ex.Name] = true
				if ex.Lang() != track.ID {
					t.Errorf("%s: language %s in the %s track", ex.Name, ex.Lang(), track.ID)
				}
				if ex.Lang() == "js" && !strings.HasPrefix(ex.Name, "js-") {
					t.Errorf("%s: JS names start with js-", ex.Name)
				}
				if len(ex.Tests) == 0 || ex.Starter == "" || ex.Instructions == "" {
					t.Errorf("%s: missing tests, starter or instructions", ex.Name)
				}
				if solutions[ex.Name] == "" {
					t.Errorf("%s: no solution", ex.Name)
				}
			}
		}
		if track.MaxScore() != 100 {
			t.Errorf("%s: the last level gives %d, want 100", track.Name, track.MaxScore())
		}
	}
}
