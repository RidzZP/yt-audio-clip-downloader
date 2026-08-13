package downloader

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Metadata represents the parsed video details returned to client
type Metadata struct {
	Title     string  `json:"title"`
	Duration  float64 `json:"duration"` // in seconds
	Thumbnail string  `json:"thumbnail"`
	Channel   string  `json:"channel"`
	VideoID   string  `json:"videoId"`
}

// YtdlpMetadata is the raw structure returned by yt-dlp -J
type YtdlpMetadata struct {
	Title     string  `json:"title"`
	Duration  float64 `json:"duration"`
	Thumbnail string  `json:"thumbnail"`
	Channel   string  `json:"channel"`
	ID        string  `json:"id"`
}

// GetMetadata fetches video information using yt-dlp
func GetMetadata(videoURL string) (*Metadata, error) {
	cmd := exec.Command("yt-dlp", "-J", "--impersonate", "chrome", "--no-playlist", videoURL)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("yt-dlp metadata error: %v, stderr: %s", err, stderr.String())
	}

	var ytdlpMeta YtdlpMetadata
	if err := json.Unmarshal(stdout.Bytes(), &ytdlpMeta); err != nil {
		return nil, fmt.Errorf("failed to parse yt-dlp output: %v", err)
	}

	return &Metadata{
		Title:     ytdlpMeta.Title,
		Duration:  ytdlpMeta.Duration,
		Thumbnail: ytdlpMeta.Thumbnail,
		Channel:   ytdlpMeta.Channel,
		VideoID:   ytdlpMeta.ID,
	}, nil
}

// DownloadAudio downloads the best audio track of a video to the destination directory
func DownloadAudio(videoURL string, destDir string) (string, error) {
	// Output pattern: destDir/input.ext
	outputPathPattern := filepath.Join(destDir, "input.%(ext)s")
	cmd := exec.Command("yt-dlp", "-f", "ba", "--impersonate", "chrome", "-o", outputPathPattern, "--no-playlist", videoURL)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("yt-dlp download error: %v, stderr: %s", err, stderr.String())
	}

	// Read destination directory to find the downloaded input file
	files, err := os.ReadDir(destDir)
	if err != nil {
		return "", fmt.Errorf("failed to read destination directory: %v", err)
	}

	for _, file := range files {
		if !file.IsDir() && strings.HasPrefix(file.Name(), "input.") {
			return filepath.Join(destDir, file.Name()), nil
		}
	}

	return "", fmt.Errorf("downloaded file not found in directory %s", destDir)
}
