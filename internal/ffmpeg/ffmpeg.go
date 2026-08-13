package ffmpeg

import (
	"bytes"
	"fmt"
	"os/exec"
)

// TrimAndConvertToMP3 runs ffmpeg to trim and convert input audio to a 192kbps MP3
func TrimAndConvertToMP3(inputFile, startTime, endTime, outputFile string) error {
	// Args:
	// -y: overwrite output files
	// -ss <start>: seek to start time
	// -to <end>: stop at end time
	// -i <input>: input file path
	// -b:a 192k: set audio bitrate to 192 kbps
	args := []string{"-y"}
	if startTime != "" {
		args = append(args, "-ss", startTime)
	}
	if endTime != "" {
		args = append(args, "-to", endTime)
	}
	args = append(args, "-i", inputFile, "-b:a", "192k", outputFile)

	cmd := exec.Command("ffmpeg", args...)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("ffmpeg error: %v, stderr: %s", err, stderr.String())
	}

	return nil
}
