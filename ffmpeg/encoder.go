// Package ffmpeg wraps the ffmpeg and ffprobe binaries for encoding frames to
// video files and decoding video files into images.
package ffmpeg

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"io"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// EncodeOptions configures an Encoder.
type EncodeOptions struct {
	Width, Height int
	FPS           float64
	// AudioFrom, if set, copies the audio track of this file into the output.
	AudioFrom string
}

// Encoder pipes raw RGBA frames into an ffmpeg process.
type Encoder struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stderr *bytes.Buffer
	opts   EncodeOptions
}

// SupportedOutput reports whether path has an extension the encoder handles.
func SupportedOutput(path string) bool {
	_, ok := codecArgs[strings.ToLower(filepath.Ext(path))]
	return ok
}

var codecArgs = map[string][]string{
	".mp4":  {"-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "18", "-preset", "medium", "-movflags", "+faststart"},
	".mov":  {"-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "18"},
	".webm": {"-c:v", "libvpx-vp9", "-pix_fmt", "yuv420p", "-b:v", "0", "-crf", "30"},
	".gif":  {"-filter_complex", "[0:v]split[a][b];[a]palettegen=stats_mode=diff[p];[b][p]paletteuse=dither=bayer:bayer_scale=3"},
}

// NewEncoder starts ffmpeg writing to path. The container and codec are
// chosen from the file extension (.mp4, .mov, .webm, .gif).
func NewEncoder(ctx context.Context, path string, opts EncodeOptions) (*Encoder, error) {
	codec, ok := codecArgs[strings.ToLower(filepath.Ext(path))]
	if !ok {
		return nil, fmt.Errorf("unsupported output format %q (use .mp4, .mov, .webm or .gif)", filepath.Ext(path))
	}
	if opts.Width%2 != 0 || opts.Height%2 != 0 {
		return nil, fmt.Errorf("video size %dx%d must be even", opts.Width, opts.Height)
	}
	args := []string{
		"-hide_banner", "-loglevel", "error", "-y",
		"-f", "rawvideo", "-pix_fmt", "rgba",
		"-s", fmt.Sprintf("%dx%d", opts.Width, opts.Height),
		"-r", strconv.FormatFloat(opts.FPS, 'f', -1, 64),
		"-i", "-",
	}
	if opts.AudioFrom != "" {
		args = append(args, "-i", opts.AudioFrom, "-map", "0:v", "-map", "1:a?", "-c:a", "aac", "-shortest")
	}
	args = append(append(args, codec...), path)

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	stderr := &bytes.Buffer{}
	cmd.Stderr = stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("ffmpeg stdin: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start ffmpeg (is it installed?): %w", err)
	}
	return &Encoder{cmd: cmd, stdin: stdin, stderr: stderr, opts: opts}, nil
}

// Write sends one frame. The image must match the configured size.
func (e *Encoder) Write(img *image.RGBA) error {
	b := img.Bounds()
	if b.Dx() != e.opts.Width || b.Dy() != e.opts.Height {
		return fmt.Errorf("frame size %dx%d, want %dx%d", b.Dx(), b.Dy(), e.opts.Width, e.opts.Height)
	}
	if _, err := e.stdin.Write(img.Pix); err != nil {
		return fmt.Errorf("write frame to ffmpeg: %w: %s", err, e.stderr.String())
	}
	return nil
}

// Close finishes the stream and waits for ffmpeg to write the file.
func (e *Encoder) Close() error {
	if err := e.stdin.Close(); err != nil {
		return fmt.Errorf("close ffmpeg stdin: %w", err)
	}
	if err := e.cmd.Wait(); err != nil {
		return fmt.Errorf("ffmpeg: %w: %s", err, strings.TrimSpace(e.stderr.String()))
	}
	return nil
}
