package main

import (
	"os"
	"strconv"
)

type settings struct {
	Sandbox       string
	RunnerImage   string
	RequireLogin  bool
	SecureCookies bool
	MaxRuns       int
	ExamMinutes   int
	BackupDir     string
	BackupKeep    int
	InviteCode    string
}

var config settings

func loadConfig() {
	config = settings{
		Sandbox:       os.Getenv("EXITZERO_SANDBOX"),
		RunnerImage:   os.Getenv("EXITZERO_RUNNER_IMAGE"),
		RequireLogin:  os.Getenv("EXITZERO_REQUIRE_LOGIN") == "1",
		SecureCookies: os.Getenv("EXITZERO_SECURE_COOKIES") == "1",
		MaxRuns:       envInt("EXITZERO_MAX_RUNS", 2),
		ExamMinutes:   envInt("EXITZERO_EXAM_MINUTES", 180),
		BackupDir:     os.Getenv("EXITZERO_BACKUP_DIR"),
		BackupKeep:    envInt("EXITZERO_BACKUP_KEEP", 14),
		InviteCode:    os.Getenv("EXITZERO_INVITE_CODE"),
	}
	if config.RunnerImage == "" {
		config.RunnerImage = "exitzero"
	}
}

func envInt(name string, fallback int) int {
	if n, err := strconv.Atoi(os.Getenv(name)); err == nil && n > 0 {
		return n
	}
	return fallback
}
