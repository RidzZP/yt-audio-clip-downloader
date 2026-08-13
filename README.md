# YouTube Audio Clip Downloader

A premium, glassmorphic web application to extract and trim audio clips from YouTube videos and download them in high-quality MP3 format.

---

## Quick Start (with Docker)

### 1. Build and Run
Open your terminal in this directory and execute:
```bash
docker compose up -d --build
```

### 2. Access the Web App
Open your browser and navigate to:
**[http://localhost:8083](http://localhost:8083)**

### 3. Stop the Container
To stop the app:
```bash
docker compose down
```

---

## Features
* **Time Range Trimming**: Enter the start time and end time in `HH:MM:SS` format.
* **Premium Dark Mode UI**: A glowing, modern layout with real-time conversion progress polling.
* **No Throttling (PO-Token/TLS Fingerprint Bypass)**: Built-in Deno and `curl-cffi` TLS impersonation to bypass YouTube's HTTP 403 Forbidden blocks.
* **Auto-Cleanup**: Temporary directories are isolated and automatically deleted 15 minutes after completion, or immediately after download.

For more advanced configuration or local development without Docker, refer to [guide.md](guide.md).
