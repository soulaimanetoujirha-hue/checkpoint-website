package main

import (
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func startBackups(dir string, keep int) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		log.Println("backups are off:", err)
		return
	}
	go func() {
		for {
			if err := backupToday(dir, keep); err != nil {
				log.Println("backup error:", err)
			}
			time.Sleep(time.Hour)
		}
	}()
}

func backupToday(dir string, keep int) error {
	name := filepath.Join(dir, "exitzero-"+time.Now().Format("2006-01-02")+".db")
	if _, err := os.Stat(name); err == nil {
		return nil
	}
	if _, err := db.Exec(`VACUUM INTO ?`, name); err != nil {
		return err
	}
	log.Println("backup saved:", name)

	files, err := filepath.Glob(filepath.Join(dir, "exitzero-*.db"))
	if err != nil {
		return err
	}
	sort.Strings(files)
	for len(files) > keep {
		if strings.HasSuffix(files[0], ".db") {
			os.Remove(files[0])
		}
		files = files[1:]
	}
	return nil
}
