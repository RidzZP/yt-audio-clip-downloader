# Product Requirements Document (PRD)

## 1. Overview

### Product Name

YouTube Audio Clip Downloader

### Objective

Membangun aplikasi web yang memungkinkan pengguna mengambil audio dari video YouTube dan mengunduhnya dalam format MP3 berdasarkan rentang waktu tertentu (start time dan end time).

### Problem Statement

Pengguna sering hanya membutuhkan sebagian kecil audio dari sebuah video YouTube, misalnya:

* Potongan podcast
* Cuplikan lagu untuk referensi
* Kutipan ceramah
* Sound effect
* Materi pembelajaran

Saat ini pengguna harus mengunduh seluruh audio/video terlebih dahulu lalu memotongnya menggunakan aplikasi lain.

### Solution

Aplikasi menyediakan:

1. Input URL YouTube.
2. Input waktu mulai.
3. Input waktu selesai.
4. Preview informasi video.
5. Proses ekstraksi audio.
6. Pemotongan audio sesuai rentang waktu.
7. Download hasil dalam format MP3.

---

# 2. Goals

## Functional Goals

* Mengambil metadata video YouTube.
* Memvalidasi URL YouTube.
* Mengizinkan pengguna menentukan start time dan end time.
* Mengekstrak audio dari video.
* Memotong audio sesuai rentang waktu.
* Menghasilkan file MP3.
* Menyediakan link download.

## Non Functional Goals

* Waktu proses < 30 detik untuk video normal.
* Mendukung file hingga durasi video 4 jam.
* UI responsif desktop dan mobile.
* Auto cleanup file sementara.
* Aman terhadap abuse.

---

# 3. User Stories

### US-001

Sebagai pengguna

Saya ingin memasukkan URL YouTube

Agar saya dapat mengambil audio dari video tersebut.

### US-002

Sebagai pengguna

Saya ingin menentukan waktu mulai

Agar audio hanya diambil dari bagian yang saya butuhkan.

### US-003

Sebagai pengguna

Saya ingin menentukan waktu selesai

Agar audio berhenti pada bagian yang saya tentukan.

### US-004

Sebagai pengguna

Saya ingin mengunduh hasil dalam format MP3

Agar dapat digunakan secara offline.

### US-005

Sebagai pengguna

Saya ingin melihat informasi video

Agar memastikan video yang diproses sudah benar.

---

# 4. Scope

## In Scope

* URL YouTube
* Validasi URL
* Metadata video
* MP3 export
* Audio trimming
* Download file
* Progress status
* Error handling
* Auto delete temporary file

## Out of Scope (V1)

* Video editing
* Video download
* User account
* Playlist download
* Batch processing
* Cloud storage
* Subtitle extraction
* Multi-format export

---

# 5. Functional Requirements

## FR-001 URL Submission

User dapat memasukkan:

```text
https://www.youtube.com/watch?v=VIDEO_ID
```

atau

```text
https://youtu.be/VIDEO_ID
```

### Validation

* URL wajib valid
* URL wajib mengarah ke video YouTube
* URL tidak boleh kosong

---

## FR-002 Metadata Retrieval

Sistem mengambil metadata video menggunakan yt-dlp.

Data yang ditampilkan:

* Title
* Duration
* Thumbnail
* Channel Name
* Video ID

Contoh response:

```json
{
  "title": "Sample Video",
  "duration": 3600,
  "thumbnail": "...",
  "channel": "Channel Name",
  "videoId": "abc123"
}
```

---

## FR-003 Time Range Selection

User dapat mengisi:

```text
Start Time
End Time
```

Format:

```text
HH:MM:SS
```

Contoh:

```text
00:01:30
00:03:45
```

Validation:

* Start >= 0
* End > Start
* End <= Video Duration

---

## FR-004 Audio Extraction

Sistem menggunakan yt-dlp untuk mengambil audio terbaik.

Command reference:

```bash
yt-dlp -f ba
```

Supported source:

* YouTube

Output sementara:

```text
webm
m4a
opus
```

---

## FR-005 Audio Trimming

Sistem menggunakan FFmpeg.

Contoh:

```bash
ffmpeg -i input.webm \
-ss 00:01:30 \
-to 00:03:45 \
output.mp3
```

Output:

```text
MP3
```

Bitrate default:

```text
192 kbps
```

---

## FR-006 Download Result

Setelah proses selesai:

User mendapatkan:

```json
{
  "status": "completed",
  "downloadUrl": "/download/file.mp3"
}
```

Download URL berlaku:

```text
15 menit
```

Setelah itu file dihapus otomatis.

---

## FR-007 Job Status

Endpoint status:

```http
GET /jobs/{id}
```

Response:

```json
{
  "jobId": "123",
  "status": "processing",
  "progress": 70
}
```

Status:

* queued
* processing
* completed
* failed

---

# 6. API Design

## Create Job

### Request

```http
POST /api/jobs
```

```json
{
  "url": "https://youtube.com/watch?v=abc123",
  "startTime": "00:01:30",
  "endTime": "00:03:45"
}
```

### Response

```json
{
  "jobId": "uuid",
  "status": "queued"
}
```

---

## Get Job Status

```http
GET /api/jobs/{jobId}
```

Response:

```json
{
  "jobId": "uuid",
  "status": "processing",
  "progress": 55
}
```

---

## Download Result

```http
GET /api/jobs/{jobId}/download
```

Response:

```text
audio/mpeg
```

---

# 7. UI Requirements

## Main Page

Fields:

### Video URL

```text
[________________________]
```

### Start Time

```text
[00:00:00]
```

### End Time

```text
[00:00:00]
```

### Action Button

```text
[Generate MP3]
```

---

## Video Preview Card

Menampilkan:

* Thumbnail
* Video title
* Duration
* Channel

---

## Progress Component

Menampilkan:

```text
Preparing...
Downloading...
Extracting Audio...
Converting...
Completed
```

Progress bar:

```text
0 - 100%
```

---

# 8. Security Requirements

## Rate Limiting

Per IP:

```text
20 requests/hour
```

---

## Input Validation

Validasi:

* URL
* Time range
* Payload size

---

## Temporary File Cleanup

Semua file sementara harus:

```text
Dihapus otomatis setelah:
- Download berhasil
atau
- 15 menit setelah dibuat
```

---

## File Isolation

Setiap job memiliki folder sendiri:

```text
/tmp/jobs/{jobId}
```

---

# 9. Suggested Tech Stack

## Backend

* Golang 1.25+
* Gin atau Fiber

## Processing

* yt-dlp
* ffmpeg

## Queue

V1:

* In-memory queue

V2:

* Redis + Asynq

## Storage

* Local filesystem

V2:

* S3 Compatible Storage

## Container

* Docker
* Docker Compose

---

# 10. Folder Structure

```text
project/
├── cmd/
├── internal/
│   ├── api/
│   ├── jobs/
│   ├── downloader/
│   ├── ffmpeg/
│   ├── storage/
│   └── queue/
├── web/
├── configs/
├── scripts/
├── Dockerfile
└── docker-compose.yml
```

---

# 11. Success Metrics

* Job success rate > 95%
* Average processing time < 30 detik
* Error rate < 5%
* Download success rate > 98%

---

# 12. Future Enhancements

* WAV export
* AAC export
* Multiple clips in one request
* Audio normalization
* Noise reduction
* Podcast clipping
* Shareable download link
* Cloud storage integration
* User authentication
* Background processing with Redis queue
* Waveform audio selector
* Drag-and-drop timeline editor
