package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
)

type ffprobeOutput struct {
	Streams []struct {
		CodecType string `json:"codec_type"`
		Width     int    `json:"width"`
		Height    int    `json:"height"`
	} `json:"streams"`
}

func getVideoAspectRatio(filePath string) (string, error) {
	cmd := exec.Command("ffprobe", "-v", "error", "-print_format", "json", "-show_streams", filePath)

	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("Error running the ffprobe command: %s", err)
	}

	var probeData ffprobeOutput
	if err := json.Unmarshal(out.Bytes(), &probeData); err != nil {
		return "", fmt.Errorf("failed to parse ffprobe output: %w", err)
	}

	if probeData.Streams[0].Width > 0 && probeData.Streams[0].Height > 0 {
		if probeData.Streams[0].Width > probeData.Streams[0].Height {
			return "16:9", nil
		}
		if probeData.Streams[0].Height > probeData.Streams[0].Width {
			return "9:16", nil
		}
		return "other", nil
	}

	return "", fmt.Errorf("no video stream found in %s", filePath)
}
