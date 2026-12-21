package ffmpeg

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"iter"
	"math"
	"os/exec"
	"strconv"
	"strings"
)

// Info describes the first video stream of a file as it is displayed:
// rotation metadata and non-square pixels are already applied to the size.
type Info struct {
	Width, Height int
	FPS           float64
	// Duration is the container length in seconds, or 0 when unknown.
	Duration float64
}

// Probe reads the display size and frame rate of path with ffprobe.
func Probe(ctx context.Context, path string) (Info, error) {
	if err := lookFFprobe(); err != nil {
		return Info{}, err
	}
	out, err := exec.CommandContext(ctx, "ffprobe",
		"-v", "error", "-select_streams", "v:0",
		"-show_entries", "stream=width,height,r_frame_rate,sample_aspect_ratio:stream_side_data=rotation:format=duration",
		"-of", "json", path,
	).Output()
	if err != nil {
		if ee, ok := errors.AsType[*exec.ExitError](err); ok {
			return Info{}, fmt.Errorf("ffprobe %s: %s", path, strings.TrimSpace(string(ee.Stderr)))
		}
		return Info{}, fmt.Errorf("run ffprobe: %w", err)
	}
	return parseProbe(out)
}

type probeOutput struct {
	Streams []struct {
		Width        int    `json:"width"`
		Height       int    `json:"height"`
		FrameRate    string `json:"r_frame_rate"`
		SampleAspect string `json:"sample_aspect_ratio"`
		SideData     []struct {
			Rotation float64 `json:"rotation"`
		} `json:"side_data_list"`
	} `json:"streams"`
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
}

func parseProbe(data []byte) (Info, error) {
	var out probeOutput
	if err := json.Unmarshal(data, &out); err != nil {
		return Info{}, fmt.Errorf("parse ffprobe output: %w", err)
	}
	if len(out.Streams) == 0 || out.Streams[0].Width <= 0 || out.Streams[0].Height <= 0 {
		return Info{}, errors.New("no video stream found")
	}
	st := out.Streams[0]
	w, h := st.Width, st.Height
	if sar := parseRatio(st.SampleAspect, ":"); sar > 0 {
		w = int(math.Round(float64(w) * sar))
	}
	for _, sd := range st.SideData {
		if math.Mod(math.Abs(sd.Rotation), 180) == 90 {
			w, h = h, w
		}
	}
	duration, _ := strconv.ParseFloat(out.Format.Duration, 64)
	return Info{Width: w, Height: h, FPS: parseRate(st.FrameRate), Duration: duration}, nil
}

func parseRate(s string) float64 {
	return parseRatio(s, "/")
}

// parseRatio reads "a<sep>b" or a plain number. Invalid input yields 0.
func parseRatio(s, sep string) float64 {
	num, den, ok := strings.Cut(s, sep)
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
//
// Each yielded image reuses one buffer: pixels stay valid only until the next
// yield from the same sequence. Copy the image (or read it before the next
// iteration) if you need to keep a frame.
func Decode(ctx context.Context, path string, opts DecodeOptions) iter.Seq2[*image.RGBA, error] {
	return func(yield func(*image.RGBA, error) bool) {
		if opts.Width <= 0 || opts.Height <= 0 {
			yield(nil, fmt.Errorf("invalid decode size %dx%d", opts.Width, opts.Height))
			return
		}
		if err := lookFFmpeg(); err != nil {
			yield(nil, err)
			return
		}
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
			yield(nil, fmt.Errorf("start ffmpeg: %w", err))
			return
		}
		waited := false
		defer func() {
			if !waited {
				cancel()
				_ = cmd.Wait()
			}
		}()

		img := image.NewRGBA(image.Rect(0, 0, opts.Width, opts.Height))
		var readErr error
		for {
			if _, readErr = io.ReadFull(stdout, img.Pix); readErr != nil {
				break
			}
			if !yield(img, nil) {
				return
			}
		}
		if !errors.Is(readErr, io.EOF) {
			cancel()
		}
		waited = true
		waitErr := cmd.Wait()
		switch {
		case waitErr != nil:
			yield(nil, fmt.Errorf("ffmpeg decode %s: %w: %s", path, waitErr, strings.TrimSpace(stderr.String())))
		case !errors.Is(readErr, io.EOF):
			yield(nil, fmt.Errorf("read frame from ffmpeg: %w", readErr))
		}
	}
}
