package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"os"
	"os/exec"
	"sync"
	"time"
)

type job struct {
	Exercise Exercise `json:"exercise"`
	Code     string   `json:"code"`
}

func runJob() {
	var j job
	if err := json.NewDecoder(os.Stdin).Decode(&j); err != nil {
		json.NewEncoder(os.Stdout).Encode(runResponse{Error: "bad job"})
		return
	}
	json.NewEncoder(os.Stdout).Encode(runLocal(j.Exercise, j.Code))
}

func runInDocker(ex Exercise, code string) runResponse {
	input, err := json.Marshal(job{Exercise: ex, Code: code})
	if err != nil {
		return runResponse{Error: "could not prepare the tests", Total: len(ex.Tests)}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "run", "-i", "--rm",
		"--network", "none",
		"--memory", "256m", "--memory-swap", "256m",
		"--cpus", "1",
		"--pids-limit", "128",
		"--cap-drop", "ALL",
		"--security-opt", "no-new-privileges",
		"--user", "10001:10001",
		"--tmpfs", "/tmp:rw,exec,size=128m",
		config.RunnerImage, "./exitzero", "-job")
	cmd.Stdin = bytes.NewReader(input)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		log.Println("sandbox error:", err, errOut.String())
		return runResponse{Error: "the test sandbox did not answer, try again", Total: len(ex.Tests)}
	}
	var result runResponse
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		return runResponse{Error: "the test sandbox gave a bad answer", Total: len(ex.Tests)}
	}
	return result
}

type limiter struct {
	mu     sync.Mutex
	active map[string]bool
	recent map[string][]time.Time
}

var runLimits = limiter{active: map[string]bool{}, recent: map[string][]time.Time{}}

const runsPerMinute = 12

func (l *limiter) start(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.active[key] {
		return false
	}
	now := time.Now()
	var kept []time.Time
	for _, t := range l.recent[key] {
		if now.Sub(t) < time.Minute {
			kept = append(kept, t)
		}
	}
	if config.Sandbox == "docker" && len(kept) >= runsPerMinute {
		l.recent[key] = kept
		return false
	}
	l.recent[key] = append(kept, now)
	l.active[key] = true
	return true
}

func (l *limiter) done(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.active, key)
}
