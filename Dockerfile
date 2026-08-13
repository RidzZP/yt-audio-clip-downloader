# Stage 1: Build the Go binary
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/server

# Stage 2: Create the runtime environment
FROM python:3.11-slim-bookworm

# Install ffmpeg, curl, and unzip (unzip is needed for Deno installation)
RUN apt-get update && apt-get install -y --no-install-recommends \
    ffmpeg \
    curl \
    unzip \
    && rm -rf /var/lib/apt/lists/*

# Install Deno (the default JS runtime preferred by newer yt-dlp versions)
RUN curl -fsSL https://deno.land/x/install/install.sh | sh && \
    mv /root/.deno/bin/deno /usr/local/bin/deno

# Install yt-dlp with curl-cffi (required for TLS browser impersonation to bypass 403 Forbidden errors)
RUN pip3 install --no-cache-dir "yt-dlp[default,curl-cffi]"

WORKDIR /app

# Copy built Go binary and static assets
COPY --from=builder /app/main .
COPY --from=builder /app/web ./web

# Create workspace directory for jobs
RUN mkdir -p /tmp/jobs && chmod 777 /tmp/jobs

# Expose server port
EXPOSE 8080

# Run the Go server
CMD ["./main"]
