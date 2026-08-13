package jobs

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
	"yt-mp3-downloader/internal/downloader"
	"yt-mp3-downloader/internal/ffmpeg"
	"yt-mp3-downloader/internal/storage"
)

type JobStatus string

const (
	StatusQueued     JobStatus = "queued"
	StatusProcessing JobStatus = "processing"
	StatusCompleted  JobStatus = "completed"
	StatusFailed     JobStatus = "failed"
)

type Job struct {
	ID           string    `json:"jobId"`
	URL          string    `json:"url"`
	StartTime    string    `json:"startTime"`
	EndTime      string    `json:"endTime"`
	Status       JobStatus `json:"status"`
	Progress     int       `json:"progress"` // 0 to 100
	Message      string    `json:"message"`  // e.g., "Downloading...", "Converting..."
	ErrorMessage string    `json:"errorMessage,omitempty"`
	OutputPath   string    `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
}

type Manager struct {
	jobs    map[string]*Job
	queue   chan *Job
	mu      sync.RWMutex
	workers int
}

func NewManager(workers int, queueSize int) *Manager {
	return &Manager{
		jobs:    make(map[string]*Job),
		queue:   make(chan *Job, queueSize),
		workers: workers,
	}
}

func (m *Manager) CreateJob(url string, startTime string, endTime string) (*Job, error) {
	jobID := uuid.New().String()
	job := &Job{
		ID:        jobID,
		URL:       url,
		StartTime: startTime,
		EndTime:   endTime,
		Status:    StatusQueued,
		Progress:  0,
		Message:   "Queued",
		CreatedAt: time.Now(),
	}

	m.mu.Lock()
	m.jobs[jobID] = job
	m.mu.Unlock()

	select {
	case m.queue <- job:
		return job, nil
	default:
		// Queue full
		m.mu.Lock()
		job.Status = StatusFailed
		job.ErrorMessage = "Server job queue is full. Please try again later."
		m.mu.Unlock()
		return nil, fmt.Errorf("queue full")
	}
}

func (m *Manager) GetJob(jobID string) (*Job, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	job, exists := m.jobs[jobID]
	if exists {
		// Return a copy to avoid race conditions when read by router
		return &Job{
			ID:           job.ID,
			URL:          job.URL,
			StartTime:    job.StartTime,
			EndTime:      job.EndTime,
			Status:       job.Status,
			Progress:     job.Progress,
			Message:      job.Message,
			ErrorMessage: job.ErrorMessage,
			CreatedAt:    job.CreatedAt,
		}, true
	}
	return nil, false
}

func (m *Manager) GetJobOutputPath(jobID string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	job, exists := m.jobs[jobID]
	if exists && job.Status == StatusCompleted {
		return job.OutputPath, true
	}
	return "", false
}

func (m *Manager) StartWorkers() {
	for i := 0; i < m.workers; i++ {
		go m.worker()
	}
}

func (m *Manager) worker() {
	for job := range m.queue {
		m.processJob(job)
	}
}

func (m *Manager) updateJobProgress(jobID string, status JobStatus, progress int, msg string, errMsg string, outputPath string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if job, exists := m.jobs[jobID]; exists {
		job.Status = status
		job.Progress = progress
		job.Message = msg
		job.ErrorMessage = errMsg
		if outputPath != "" {
			job.OutputPath = outputPath
		}
	}
}

func (m *Manager) processJob(job *Job) {
	log.Printf("Starting job %s for %s", job.ID, job.URL)
	m.updateJobProgress(job.ID, StatusProcessing, 10, "Preparing...", "", "")

	// 1. Create workspace directory
	jobDir, err := storage.CreateJobDir(job.ID)
	if err != nil {
		log.Printf("Job %s failed creating dir: %v", job.ID, err)
		m.updateJobProgress(job.ID, StatusFailed, 10, "Failed to prepare workspace", err.Error(), "")
		return
	}

	m.updateJobProgress(job.ID, StatusProcessing, 20, "Downloading...", "", "")

	// 2. Download audio
	inputPath, err := downloader.DownloadAudio(job.URL, jobDir)
	if err != nil {
		log.Printf("Job %s failed downloading audio: %v", job.ID, err)
		m.updateJobProgress(job.ID, StatusFailed, 20, "Failed downloading audio from YouTube", err.Error(), "")
		storage.DeleteJobDir(job.ID)
		return
	}

	m.updateJobProgress(job.ID, StatusProcessing, 60, "Extracting Audio...", "", "")

	// 3. Trim and convert using ffmpeg
	outputPath := filepath.Join(jobDir, "output.mp3")
	err = ffmpeg.TrimAndConvertToMP3(inputPath, job.StartTime, job.EndTime, outputPath)
	if err != nil {
		log.Printf("Job %s failed conversion: %v", job.ID, err)
		m.updateJobProgress(job.ID, StatusFailed, 60, "Failed to convert audio using ffmpeg", err.Error(), "")
		storage.DeleteJobDir(job.ID)
		return
	}

	// 4. Remove original input file to save space immediately
	if err := os.Remove(inputPath); err != nil {
		log.Printf("Job %s: warning: failed to delete input file %s: %v", job.ID, inputPath, err)
	}

	m.updateJobProgress(job.ID, StatusProcessing, 90, "Converting...", "", "")
	time.Sleep(300 * time.Millisecond) // micro-delay for smoother UI update transition

	m.updateJobProgress(job.ID, StatusCompleted, 100, "Completed", "", outputPath)
	log.Printf("Job %s completed successfully", job.ID)
}
