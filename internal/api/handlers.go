package api

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"yt-mp3-downloader/internal/downloader"
	"yt-mp3-downloader/internal/jobs"
	"yt-mp3-downloader/internal/storage"
)

type Handlers struct {
	mgr *jobs.Manager
}

// RegisterHandlers registers handlers to the Gin engine
func RegisterHandlers(r *gin.Engine, mgr *jobs.Manager) {
	h := &Handlers{mgr: mgr}

	api := r.Group("/api")
	api.Use(CORSMiddleware())
	{
		api.GET("/metadata", h.GetMetadata)
		api.POST("/jobs", h.CreateJob)
		api.GET("/jobs/:jobId", h.GetJobStatus)
		api.GET("/jobs/:jobId/download", h.DownloadResult)
	}
}

// validateAndExtractVideoID validates YouTube URL and extracts 11-char ID
func validateAndExtractVideoID(rawURL string) (string, bool) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", false
	}

	host := strings.ToLower(u.Host)
	if !strings.Contains(host, "youtube.com") && !strings.Contains(host, "youtu.be") {
		return "", false
	}

	if host == "youtu.be" {
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) > 0 {
			videoID := parts[0]
			// Strip query parameters if any (like ?si=...)
			if idx := strings.Index(videoID, "?"); idx != -1 {
				videoID = videoID[:idx]
			}
			if len(videoID) == 11 {
				return videoID, true
			}
		}
		return "", false
	}

	if strings.Contains(host, "youtube.com") {
		if strings.HasPrefix(u.Path, "/watch") {
			q := u.Query()
			videoID := q.Get("v")
			if len(videoID) == 11 {
				return videoID, true
			}
		}
		if strings.HasPrefix(u.Path, "/shorts/") {
			parts := strings.Split(strings.Trim(u.Path, "/"), "/")
			if len(parts) >= 2 {
				videoID := parts[1]
				if idx := strings.Index(videoID, "?"); idx != -1 {
					videoID = videoID[:idx]
				}
				if len(videoID) == 11 {
					return videoID, true
				}
			}
		}
		if strings.HasPrefix(u.Path, "/embed/") {
			parts := strings.Split(strings.Trim(u.Path, "/"), "/")
			if len(parts) >= 2 {
				videoID := parts[1]
				if idx := strings.Index(videoID, "?"); idx != -1 {
					videoID = videoID[:idx]
				}
				if len(videoID) == 11 {
					return videoID, true
				}
			}
		}
	}

	return "", false
}

// parseTimeToSeconds parses HH:MM:SS format to integer seconds
func parseTimeToSeconds(timeStr string) (int, error) {
	parts := strings.Split(timeStr, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid time format, expected HH:MM:SS")
	}
	hours, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, err
	}
	minutes, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, err
	}
	seconds, err := strconv.Atoi(parts[2])
	if err != nil {
		return 0, err
	}

	if hours < 0 || minutes < 0 || minutes >= 60 || seconds < 0 || seconds >= 60 {
		return 0, fmt.Errorf("invalid time values")
	}

	return hours*3600 + minutes*60 + seconds, nil
}

// GetMetadata returns YouTube video details
func (h *Handlers) GetMetadata(c *gin.Context) {
	videoURL := c.Query("url")
	if videoURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url parameter is required"})
		return
	}

	if _, ok := validateAndExtractVideoID(videoURL); !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid YouTube URL format"})
		return
	}

	metadata, err := downloader.GetMetadata(videoURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to fetch metadata: %v", err)})
		return
	}

	c.JSON(http.StatusOK, metadata)
}

type CreateJobRequest struct {
	URL       string `json:"url" binding:"required"`
	StartTime string `json:"startTime" binding:"required"`
	EndTime   string `json:"endTime" binding:"required"`
}

// CreateJob queues a new audio trimming job
func (h *Handlers) CreateJob(c *gin.Context) {
	var req CreateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if _, ok := validateAndExtractVideoID(req.URL); !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid YouTube URL format"})
		return
	}

	startSec, err := parseTimeToSeconds(req.StartTime)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid startTime format: %v", err)})
		return
	}

	endSec, err := parseTimeToSeconds(req.EndTime)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid endTime format: %v", err)})
		return
	}

	if startSec < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "startTime must be non-negative"})
		return
	}

	if endSec <= startSec {
		c.JSON(http.StatusBadRequest, gin.H{"error": "endTime must be after startTime"})
		return
	}

	// Validate endSec against video duration
	metadata, err := downloader.GetMetadata(req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to validate video: %v", err)})
		return
	}

	if float64(endSec) > metadata.Duration {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("endTime (%s) exceeds video duration (%.0fs)", req.EndTime, metadata.Duration)})
		return
	}

	// Queue job
	job, err := h.mgr.CreateJob(req.URL, req.StartTime, req.EndTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to queue job: queue is full"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"jobId":  job.ID,
		"status": job.Status,
	})
}

// GetJobStatus checks status of a running job
func (h *Handlers) GetJobStatus(c *gin.Context) {
	jobID := c.Param("jobId")
	job, exists := h.mgr.GetJob(jobID)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return
	}

	resp := gin.H{
		"jobId":    job.ID,
		"status":   job.Status,
		"progress": job.Progress,
		"message":  job.Message,
	}

	if job.Status == jobs.StatusFailed {
		resp["error"] = job.ErrorMessage
	} else if job.Status == jobs.StatusCompleted {
		resp["downloadUrl"] = fmt.Sprintf("/api/jobs/%s/download", job.ID)
	}

	c.JSON(http.StatusOK, resp)
}

// DownloadResult serves the trimmed audio and starts deletion
func (h *Handlers) DownloadResult(c *gin.Context) {
	jobID := c.Param("jobId")
	outputPath, exists := h.mgr.GetJobOutputPath(jobID)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found or job not completed"})
		return
	}

	c.Header("Content-Disposition", "attachment; filename=clip.mp3")
	c.Header("Content-Type", "audio/mpeg")
	c.File(outputPath)

	// Clean up job files asynchronously after client begins/finishes downloading
	go func() {
		time.Sleep(5 * time.Second)
		storage.DeleteJobDir(jobID)
	}()
}
