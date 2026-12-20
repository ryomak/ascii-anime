package anim

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ryomak/ascii-anime/ffmpeg"
	"github.com/ryomak/ascii-anime/frame"
	"github.com/ryomak/ascii-anime/render"
	"github.com/ryomak/ascii-anime/seq"
)

const (
	altScreenOn  = "\x1b[?1049h\x1b[?25l\x1b[2J"
	altScreenOff = "\x1b[0m\x1b[?25h\x1b[?1049l"
)

// Play draws src to a terminal at fps, using the alternate screen and
// redrawing only changed cells. It returns when src ends or ctx is done.
func Play(ctx context.Context, w io.Writer, src Source, fps float64) error {
	if _, err := io.WriteString(w, altScreenOn); err != nil {
		return err
	}
	defer io.WriteString(w, altScreenOff) //nolint:errcheck // best-effort terminal restore

	tick := time.NewTicker(time.Duration(float64(time.Second) / fps))
	defer tick.Stop()
	var prev *frame.Frame
	for f, err := range seq.WithContext(ctx, src) {
		if err != nil {
			return err
		}
		if err := render.Diff(w, prev, f); err != nil {
			return fmt.Errorf("draw frame: %w", err)
		}
		prev = f
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
	return nil
}

// ExportOptions configures Export.
type ExportOptions struct {
	FPS float64
	// Scale enlarges each character cell (video outputs only).
	Scale int
	// AudioFrom copies the audio track of this file (video outputs only).
	AudioFrom string
	// Progress, if set, is called after each frame is written.
	Progress func(frames int)
}

// Export writes src to path. The format follows the extension: .mp4, .mov,
// .webm and .gif are encoded with ffmpeg; .txt stores plain text frames and
// .ans stores ANSI-colored frames, separated by form feeds.
func Export(ctx context.Context, path string, src Source, opts ExportOptions) error {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".txt", ".ans":
		return exportText(ctx, path, src, opts)
	default:
		return exportVideo(ctx, path, src, opts)
	}
}

func exportVideo(ctx context.Context, path string, src Source, opts ExportOptions) error {
	if !ffmpeg.SupportedOutput(path) {
		return fmt.Errorf("unsupported output %q: use .mp4, .mov, .webm, .gif, .txt or .ans", filepath.Ext(path))
	}
	raster := render.NewRaster(opts.Scale)
	var enc *ffmpeg.Encoder
	n := 0
	for f, err := range seq.WithContext(ctx, src) {
		if err != nil {
			return errors.Join(err, closeEncoder(enc))
		}
		if enc == nil {
			w, h := raster.Size(f.W, f.H)
			enc, err = ffmpeg.NewEncoder(ctx, path, ffmpeg.EncodeOptions{Width: w &^ 1, Height: h &^ 1, FPS: opts.FPS, AudioFrom: opts.AudioFrom})
			if err != nil {
				return err
			}
		}
		if err := enc.Write(evenCrop(raster.Image(f))); err != nil {
			return errors.Join(err, closeEncoder(enc))
		}
		n++
		if opts.Progress != nil {
			opts.Progress(n)
		}
	}
	if enc == nil {
		return errors.New("no frames to export")
	}
	return enc.Close()
}

func closeEncoder(enc *ffmpeg.Encoder) error {
	if enc == nil {
		return nil
	}
	return enc.Close()
}

func exportText(ctx context.Context, path string, src Source, opts ExportOptions) (err error) {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	bw := bufio.NewWriter(file)
	colored := strings.EqualFold(filepath.Ext(path), ".ans")
	n := 0
	for f, ferr := range seq.WithContext(ctx, src) {
		if ferr != nil {
			return ferr
		}
		if n > 0 {
			bw.WriteString("\f\n") //nolint:errcheck // surfaced by Flush
		}
		if colored {
			err = render.ANSI(bw, f)
		} else {
			_, err = bw.WriteString(render.Plain(f))
		}
		if err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
		n++
		if opts.Progress != nil {
			opts.Progress(n)
		}
	}
	return bw.Flush()
}

// evenCrop drops a trailing odd row/column because yuv420p needs even sizes.
func evenCrop(img *image.RGBA) *image.RGBA {
	b := img.Bounds()
	w, h := b.Dx()&^1, b.Dy()&^1
	if w == b.Dx() && h == b.Dy() {
		return img
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		copy(out.Pix[y*out.Stride:y*out.Stride+w*4], img.Pix[y*img.Stride:])
	}
	return out
}
