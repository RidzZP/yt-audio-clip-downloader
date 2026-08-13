package storage

import (
	"log"
	"os"
	"path/filepath"
	"time"
)

const JobsDir = "/tmp/jobs"

// Init ensures the jobs directory exists
func Init() error {
	return os.MkdirAll(JobsDir, 0755)
}

// GetJobDir returns the directory path for a specific job
func GetJobDir(jobID string) string {
	return filepath.Join(JobsDir, jobID)
}

// CreateJobDir creates and returns the directory path for a specific job
func CreateJobDir(jobID string) (string, error) {
	dir := GetJobDir(jobID)
	err := os.MkdirAll(dir, 0755)
	return dir, err
}

// DeleteJobDir deletes the entire job directory
func DeleteJobDir(jobID string) error {
	dir := GetJobDir(jobID)
	return os.RemoveAll(dir)
}

// StartCleanupWorker starts a background goroutine to clean up directories older than maxAge
func StartCleanupWorker(maxAge time.Duration, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		for range ticker.C {
			files, err := os.ReadDir(JobsDir)
			if err != nil {
				// If directory doesn't exist yet, it's fine
				if os.IsNotExist(err) {
					continue
				}
				log.Printf("Storage cleanup error reading jobs dir: %v", err)
				continue
			}

			now := time.Now()
			for _, file := range files {
				if !file.IsDir() {
					continue
				}

				dirPath := filepath.Join(JobsDir, file.Name())
				info, err := os.Stat(dirPath)
				if err != nil {
					log.Printf("Storage cleanup error statting %s: %v", dirPath, err)
					continue
				}

				// If directory mod time is older than maxAge, delete it
				if now.Sub(info.ModTime()) > maxAge {
					log.Printf("Cleaning up expired job directory: %s (age: %v)", dirPath, now.Sub(info.ModTime()))
					if err := os.RemoveAll(dirPath); err != nil {
						log.Printf("Failed to delete expired job directory %s: %v", dirPath, err)
					}
				}
			}
		}
	}()
}
