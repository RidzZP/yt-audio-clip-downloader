document.addEventListener('DOMContentLoaded', () => {
    // UI Elements
    const videoUrlInput = document.getElementById('video-url');
    const loadBtn = document.getElementById('load-btn');
    const loadBtnText = loadBtn.querySelector('.btn-text');
    const loadBtnLoader = loadBtn.querySelector('.btn-loader');
    const urlError = document.getElementById('url-error');
    const urlErrorText = document.getElementById('error-text');

    const previewSection = document.getElementById('preview-section');
    const vidThumbnail = document.getElementById('vid-thumbnail');
    const vidDurationBadge = document.getElementById('vid-duration-badge');
    const vidTitle = document.getElementById('vid-title');
    const vidChannel = document.getElementById('vid-channel');
    const startTimeInput = document.getElementById('start-time');
    const endTimeInput = document.getElementById('end-time');
    const trimError = document.getElementById('trim-error');
    const trimErrorText = document.getElementById('trim-error-text');
    const generateBtn = document.getElementById('generate-btn');

    const progressSection = document.getElementById('progress-section');
    const progressBar = document.getElementById('progress-bar');
    const progressPercent = document.getElementById('progress-percent');
    const progressMsg = document.getElementById('progress-msg');

    const successSection = document.getElementById('success-section');
    const downloadLink = document.getElementById('download-link');
    const resetBtn = document.getElementById('reset-btn');

    // State Variables
    let currentVideoMetadata = null;
    let pollIntervalId = null;

    // Helper: Convert seconds to HH:MM:SS
    function secondsToHMS(secs) {
        const h = Math.floor(secs / 3600);
        const m = Math.floor((secs % 3600) / 60);
        const s = Math.floor(secs % 60);
        return [h, m, s].map(v => v.toString().padStart(2, '0')).join(':');
    }

    // Helper: Convert HH:MM:SS to seconds
    function hmsToSeconds(hms) {
        if (!hms || typeof hms !== 'string') return null;
        const parts = hms.trim().split(':');
        if (parts.length !== 3) return null;
        
        const h = parseInt(parts[0], 10);
        const m = parseInt(parts[1], 10);
        const s = parseInt(parts[2], 10);
        
        if (isNaN(h) || isNaN(m) || isNaN(s)) return null;
        if (h < 0 || m < 0 || m >= 60 || s < 0 || s >= 60) return null;
        
        return h * 3600 + m * 60 + s;
    }

    // Helper: Validate YouTube URL client-side
    function isValidYoutubeUrl(url) {
        if (!url) return false;
        const regExp = /^(https?:\/\/)?(www\.)?(youtube\.com\/watch\?v=|youtu\.be\/|youtube\.com\/shorts\/|youtube\.com\/embed\/)[a-zA-Z0-9_-]{11}/;
        return regExp.test(url.trim());
    }

    // Action: Fetch Metadata
    async function loadMetadata() {
        const urlValue = videoUrlInput.value.trim();
        
        // Reset previous errors & sections
        hideError(urlError);
        hideSection(previewSection);
        hideSection(progressSection);
        hideSection(successSection);
        if (pollIntervalId) clearInterval(pollIntervalId);

        if (!urlValue) {
            showError(urlError, 'Please enter a YouTube video URL');
            return;
        }

        if (!isValidYoutubeUrl(urlValue)) {
            showError(urlError, 'Invalid YouTube URL format. Must be youtube.com or youtu.be link.');
            return;
        }

        // Show button loader
        loadBtn.disabled = true;
        loadBtnText.classList.add('hidden');
        loadBtnLoader.classList.remove('hidden');

        try {
            const response = await fetch(`/api/metadata?url=${encodeURIComponent(urlValue)}`);
            const data = await response.json();

            if (!response.ok) {
                throw new Error(data.error || 'Failed to fetch video details.');
            }

            // Save state & render
            currentVideoMetadata = data;
            renderPreviewCard(data);
        } catch (error) {
            showError(urlError, error.message);
            currentVideoMetadata = null;
        } finally {
            // Hide button loader
            loadBtn.disabled = false;
            loadBtnText.classList.remove('hidden');
            loadBtnLoader.classList.add('hidden');
        }
    }

    // Render Preview Section
    function renderPreviewCard(meta) {
        vidThumbnail.src = meta.thumbnail;
        vidDurationBadge.textContent = secondsToHMS(meta.duration);
        vidTitle.textContent = meta.title;
        vidChannel.innerHTML = `<i class="fa-solid fa-user-astronaut"></i> ${meta.channel}`;
        
        // Reset Time Range inputs
        startTimeInput.value = '00:00:00';
        endTimeInput.value = secondsToHMS(meta.duration);

        hideError(trimError);
        showSection(previewSection);
        previewSection.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    }

    // Action: Submit Job
    async function generateClip() {
        hideError(trimError);

        const urlValue = videoUrlInput.value.trim();
        const startVal = startTimeInput.value.trim();
        const endVal = endTimeInput.value.trim();

        // Validations
        const startSec = hmsToSeconds(startVal);
        const endSec = hmsToSeconds(endVal);

        if (startSec === null) {
            showError(trimError, 'Start time is invalid. Use HH:MM:SS format.');
            return;
        }

        if (endSec === null) {
            showError(trimError, 'End time is invalid. Use HH:MM:SS format.');
            return;
        }

        if (startSec < 0) {
            showError(trimError, 'Start time cannot be negative.');
            return;
        }

        if (endSec <= startSec) {
            showError(trimError, 'End time must be after the start time.');
            return;
        }

        if (endSec > currentVideoMetadata.duration) {
            showError(trimError, `End time exceeds the total video duration (${secondsToHMS(currentVideoMetadata.duration)}).`);
            return;
        }

        // Hide config, show progress
        hideSection(previewSection);
        showSection(progressSection);
        updateProgress(0, 'Submitting job...');
        progressSection.scrollIntoView({ behavior: 'smooth', block: 'nearest' });

        try {
            const response = await fetch('/api/jobs', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    url: urlValue,
                    startTime: startVal,
                    endTime: endVal
                })
            });

            const data = await response.json();
            if (!response.ok) {
                throw new Error(data.error || 'Failed to submit trimming request.');
            }

            // Start polling for status
            startPolling(data.jobId);
        } catch (error) {
            updateProgress(0, 'Submission Error');
            showError(trimError, error.message);
            // Re-show config
            hideSection(progressSection);
            showSection(previewSection);
        }
    }

    // Poll Job Status
    function startPolling(jobId) {
        if (pollIntervalId) clearInterval(pollIntervalId);
        
        pollIntervalId = setInterval(async () => {
            try {
                const response = await fetch(`/api/jobs/${jobId}`);
                const data = await response.json();

                if (!response.ok) {
                    throw new Error(data.error || 'Error retrieving job status.');
                }

                if (data.status === 'queued') {
                    updateProgress(5, 'Queued in server list...');
                } else if (data.status === 'processing') {
                    updateProgress(data.progress, data.message || 'Processing...');
                } else if (data.status === 'completed') {
                    clearInterval(pollIntervalId);
                    updateProgress(100, 'Finished!');
                    setTimeout(() => showDownloadScreen(data.downloadUrl), 400);
                } else if (data.status === 'failed') {
                    clearInterval(pollIntervalId);
                    handleProcessingFailure(data.error || 'An error occurred during audio processing.');
                }
            } catch (error) {
                clearInterval(pollIntervalId);
                handleProcessingFailure(error.message);
            }
        }, 1200);
    }

    function updateProgress(percent, msg) {
        progressBar.style.width = `${percent}%`;
        progressPercent.textContent = `${percent}%`;
        progressMsg.textContent = msg;
    }

    function showDownloadScreen(downloadUrl) {
        hideSection(progressSection);
        downloadLink.href = downloadUrl;
        showSection(successSection);
        successSection.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    }

    function handleProcessingFailure(errMsg) {
        hideSection(progressSection);
        showSection(previewSection);
        showError(trimError, `Processing failed: ${errMsg}`);
    }

    // UI Utilities
    function showError(element, text) {
        element.querySelector('span').textContent = text;
        element.classList.remove('hidden');
    }

    function hideError(element) {
        element.classList.add('hidden');
    }

    function showSection(element) {
        element.classList.remove('hidden');
    }

    function hideSection(element) {
        element.classList.add('hidden');
    }

    function resetApp() {
        videoUrlInput.value = '';
        currentVideoMetadata = null;
        if (pollIntervalId) clearInterval(pollIntervalId);
        hideSection(previewSection);
        hideSection(progressSection);
        hideSection(successSection);
        hideError(urlError);
        hideError(trimError);
        window.scrollTo({ top: 0, behavior: 'smooth' });
    }

    // Event Listeners
    loadBtn.addEventListener('click', loadMetadata);
    videoUrlInput.addEventListener('keydown', (e) => {
        if (e.key === 'Enter') {
            loadMetadata();
        }
    });

    generateBtn.addEventListener('click', generateClip);
    resetBtn.addEventListener('click', resetApp);
});
