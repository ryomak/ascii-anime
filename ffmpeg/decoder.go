package ffmpeg

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"iter"
	"os/exec"
	"strconv"
	"strings"
)

// Info describes the first video stream of a file.
type Info struct {
	Width, Height int
	FPS           float64
}

// Probe reads the size and frame rate of path with ffprobe.
func Probe(ctx context.Context, path string) (Info, error) {
	out, err := exec.CommandContext(ctx, "ffprobe",
		"-v", "error", "-select_streams", "v:0",
		"-show_entries", "stream=width,height,r_frame_rate",
		"-of", "csv=p=0", path,
	).Output()
	if err != nil {
		if ee, ok := errors.AsType[*exec.ExitError](err); ok {
			return Info{}, fmt.Errorf("ffprobe %s: %s", path, strings.TrimSpace(string(ee.Stderr)))
		}
		return Info{}, fmt.Errorf("run ffprobe (is ffmpeg installed?): %w", err)
	}
	return parseProbe(strings.TrimSpace(string(out)))
}

func parseProbe(line string) (Info, error) {
	parts := strings.Split(strings.SplitN(line, "\n", 2)[0], ",")
	if len(parts) < 3 {
		return Info{}, fmt.Errorf("no video stream found (ffprobe said %q)", line)
	}
	w, errW := strconv.Atoi(parts[0])
	h, errH := strconv.Atoi(parts[1])
	if err := errors.Join(errW, errH); err != nil {
		return Info{}, fmt.Errorf("parse video size %q: %w", line, err)
	}
	return Info{Width: w, Height: h, FPS: parseRate(parts[2])}, nil
}

// parseRate turns "30000/1001" into 29.97. Unknown rates become 0.
func parseRate(s string) float64 {
	num, den, ok := strings.Cut(s, "/")
	n, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return 0
	}
	if !ok {
		return n
	}
	d, err := strconv.ParseFloat(den, 64)
	if err != nil || d == 0 {
		return 0
	}
	return n / d
}

// DecodeOptions configures Decode.
type DecodeOptions struct {
	// Width and Height are the output size; ffmpeg scales with area averaging.
	Width, Height int
	// FPS resamples the stream; 0 keeps the source rate.
	FPS float64
}

// Decode streams the frames of path as RGBA images. Stopping the loop early
// kills ffmpeg, so callers may break at any time.
func Decode(ctx context.Context, path string, opts DecodeOptions) iter.Seq2[*image.RGBA, error] {
	return func(yield func(*image.RGBA, error) bool) {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()

		vf := fmt.Sprintf("scale=%d:%d:flags=area", opts.Width, opts.Height)
		if opts.FPS > 0 {
			vf = fmt.Sprintf("fps=%s,%s", strconv.FormatFloat(opts.FPS, 'f', -1, 64), vf)
		}
		cmd := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error",
			"-i", path, "-vf", vf, "-f", "rawvideo", "-pix_fmt", "rgba", "-")
		stderr := &bytes.Buffer{}
		cmd.Stderr = stderr
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			yield(nil, fmt.Errorf("ffmpeg stdout: %w", err))
			return
		}
		if err := cmd.Start(); err != nil {
			yield(nil, fmt.Errorf("start ffmpeg (is it installed?): %w", err))
			return
		}
		waited := false
		defer func() {
			if !waited {
				cancel()
				_ = cmd.Wait() // stopped early on purpose; the kill status is expected
			}
		}()

		for {
			img := image.NewRGBA(image.Rect(0, 0, opts.Width, opts.Height))
			_, err := io.ReadFull(stdout, img.Pix)
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				yield(nil, fmt.Errorf("read frame: %w: %s", err, stderr.String()))
				return
			}
			if !yield(img, nil) {
				return
			}
		}
		waited = true
		if err := cmd.Wait(); err != nil {
			yield(nil, fmt.Errorf("ffmpeg decode %s: %w: %s", path, err, strings.TrimSpace(stderr.String())))
		}
	}
}
