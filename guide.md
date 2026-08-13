# YouTube Audio Clip Downloader - Usage Guide

This project is a web application that allows users to extract and trim audio clips from YouTube videos and download them in high-quality MP3 format.

---

## Prerequisites

Before starting, ensure you have one of the following setups:

### Recommended Setup (Fully Containerized)
* **Docker** installed on your machine.
* **Docker Compose** installed.

### Local Development Setup (Without Docker)
* **Golang 1.22+**
* **Python 3.x** (Required by `yt-dlp`)
* **FFmpeg** installed and added to your system's PATH.
* **yt-dlp** installed and added to your system's PATH.

---

## 1. Running with Docker (Recommended)

To run the application inside Docker, complete the following steps:

### Step 1: Build and start the container
Open your terminal in the project directory and run:
```bash
docker-compose up -d --build
```
This command will:
1. Compile the Go application using a multi-stage builder.
2. Install `ffmpeg` and `curl` on a Python-based base image.
3. Download the absolute latest release of `yt-dlp` dynamically.
4. Bind and expose the application on port `8083`.

### Step 2: Access the Application
Open your web browser and navigate to:
```text
http://localhost:8083
```

### Step 3: Stop the Container
To stop the container, run:
```bash
docker-compose down
```

---

## 2. Running Locally (Without Docker)

If you have installed the local development prerequisites, follow these steps:

### Step 1: Install Go dependencies
```bash
go mod download
```

### Step 2: Start the Go server
```bash
go run cmd/server/main.go
```

### Step 3: Access the Application
Open your browser and navigate to `http://localhost:8083`.

---

## 3. How to Use the Interface

1. **Enter YouTube Link**: Paste the URL of a YouTube video, Shorts, or Embed link in the input field and click **Load Video**.
2. **Review Video Metadata**: The app will fetch the video details using `yt-dlp` and display the Title, Channel, Duration, and Thumbnail.
3. **Select time range**: Set the desired **Start Time** and **End Time** for your clip in `HH:MM:SS` format. By default:
   * Start Time is prefilled to `00:00:00`.
   * End Time is prefilled to the full length of the video.
4. **Generate MP3**: Click the **Generate MP3 Clip** button.
5. **Monitor Progress**: Watch the live progress updates. The stages include:
   * `Preparing...` (Setting up job folder `/tmp/jobs/{jobId}`)
   * `Downloading...` (Fetching the best audio stream)
   * `Extracting Audio...` (Trimming using FFmpeg and exporting as 192kbps MP3)
   * `Converting...` / `Finalizing...` (Cleaning up temporary downloaded audio files)
6. **Download**: Once finished, click **Download MP3** to save the file. The download link remains valid for **15 minutes** before it is automatically deleted.

---

## 4. API Endpoints Reference

All API endpoints are prefixed with `/api`.

### Fetch Video Metadata
Retrieves details for a YouTube URL before creating a job.
* **Route**: `GET /api/metadata`
* **Query Parameters**:
  * `url`: A valid YouTube link.
* **Success Response (200 OK)**:
  ```json
  {
    "title": "Sample Video Title",
    "duration": 342,
    "thumbnail": "https://i.ytimg.com/vi/...",
    "channel": "Channel Name",
    "videoId": "abc123xyz"
  }
  ```

### Create Download Job
Queues a task to download and trim audio.
* **Route**: `POST /api/jobs`
* **Headers**: `Content-Type: application/json`
* **Request Body**:
  ```json
  {
    "url": "https://www.youtube.com/watch?v=abc123xyz",
    "startTime": "00:01:00",
    "endTime": "00:02:30"
  }
  ```
* **Success Response (202 Accepted)**:
  ```json
  {
    "jobId": "a9c2b4c1-4034-4b55-a22b-87b6a12b9d31",
    "status": "queued"
  }
  ```

### Get Job Status
Returns progress and status of a submitted job.
* **Route**: `GET /api/jobs/{jobId}`
* **Success Response (200 OK)**:
  ```json
  {
    "jobId": "a9c2b4c1-4034-4b55-a22b-87b6a12b9d31",
    "status": "processing",
    "progress": 60,
    "message": "Extracting Audio..."
  }
  ```
* **Completed Response (200 OK)**:
  ```json
  {
    "jobId": "a9c2b4c1-4034-4b55-a22b-87b6a12b9d31",
    "status": "completed",
    "progress": 100,
    "message": "Completed",
    "downloadUrl": "/api/jobs/a9c2b4c1-4034-4b55-a22b-87b6a12b9d31/download"
  }
  ```

### Download Result
Streams the processed MP3 file to the client.
* **Route**: `GET /api/jobs/{jobId}/download`
* **Success Response (200 OK)**: File stream with `Content-Type: audio/mpeg`.
* **Behavior**: Triggering this endpoint initiates a 5-second deferred deletion of the job directory (`/tmp/jobs/{jobId}`) to reclaim disk space immediately.

---

## 5. Security & Isolation Features

* **Rate Limiting**: To prevent abuse, the backend implements an IP-based rate limiter that permits a maximum of **20 requests per hour per IP**.
* **Folder Isolation**: Each job is handled in its own unique directory: `/tmp/jobs/{jobId}/`.
* **Automatic Storage Cleanup**: Stale job directories and files are automatically purged by a background Go worker if they exceed **15 minutes** of age, even if the user fails to initiate the download.
