// Package ffmpeg wraps the ffmpeg and ffprobe binaries for encoding frames to
// video files and decoding video files into images.
//
// The binaries are optional: scene playback, text export, and still-image
// conversion do not use this package. Callers that do need video should
// expect [ErrNotFound] when ffmpeg or ffprobe is missing from PATH.
package ffmpeg

import (
	"errors"
	"fmt"
	"os/exec"
)

// ErrNotFound is returned when ffmpeg or ffprobe is required but not on PATH.
var ErrNotFound = errors.New("ffmpeg is not installed")

// Require reports whether ffmpeg is on PATH. Video export needs it even when
// the source is a scene or a still image.
func Require() error {
	return lookFFmpeg()
}

func lookFFmpeg() error {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return fmt.Errorf("%w: video encode and decode need ffmpeg on PATH", ErrNotFound)
	}
	return nil
}

func lookFFprobe() error {
	if _, err := exec.LookPath("ffprobe"); err != nil {
		return fmt.Errorf("%w: reading video files needs ffprobe on PATH", ErrNotFound)
	}
	return nil
}
