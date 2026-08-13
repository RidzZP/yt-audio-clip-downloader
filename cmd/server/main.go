package main

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"yt-mp3-downloader/internal/api"
	"yt-mp3-downloader/internal/jobs"
	"yt-mp3-downloader/internal/storage"
)

func main() {
	log.Println("Initializing YouTube Audio Downloader Server...")

	// 1. Initialize Storage
	if err := storage.Init(); err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}

	// 2. Start File Cleanup Worker (deletes job folders older than 15 minutes, runs every 1 minute)
	storage.StartCleanupWorker(15*time.Minute, 1*time.Minute)

	// 3. Initialize Job Queue Manager (2 concurrent workers, queue capacity 100)
	mgr := jobs.NewManager(2, 100)
	mgr.StartWorkers()

	// 4. Set up Router
	r := gin.Default()

	// 6. Register API routes
	api.RegisterHandlers(r, mgr)

	// 7. Serve Frontend static files
	r.StaticFile("/", "./web/index.html")
	r.Static("/css", "./web/css")
	r.Static("/js", "./web/js")

	log.Println("Server starting on port 8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
