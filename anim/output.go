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

// MaxVideoSide caps the pixel width and height of exported video frames.
const MaxVideoSide = 8192

// Play draws src to a terminal at fps, using the alternate screen and
// redrawing only changed cells. It returns nil when src ends or ctx is
// canceled, since stopping playback is the normal way to end it.
func Play(ctx context.Context, w io.Writer, src Source, fps float64) (err error) {
	if err := checkFPS(fps); err != nil {
		return err
	}
	if _, err := io.WriteString(w, altScreenOn); err != nil {
		return err
	}
	defer func() {
		_, restoreErr := io.WriteString(w, altScreenOff)
		err = errors.Join(err, restoreErr)
	}()

	tick := time.NewTicker(time.Duration(float64(time.Second) / fps))
	defer tick.Stop()
	var prev *frame.Frame
	for f, err := range seq.WithContext(ctx, src) {
		if errors.Is(err, context.Canceled) {
			return nil
		}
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
// .ans stores ANSI-colored frames, separated by form feeds. On failure or
// cancellation the partial file is removed.
func Export(ctx context.Context, path string, src Source, opts ExportOptions) error {
	if err := checkFPS(opts.FPS); err != nil {
		return err
	}
	var err error
	switch strings.ToLower(filepath.Ext(path)) {
	case ".txt", ".ans":
		err = exportText(ctx, path, src, opts)
	default:
		if !ffmpeg.SupportedOutput(path) {
			return fmt.Errorf("unsupported output %q: use .mp4, .mov, .webm, .gif, .txt or .ans", filepath.Ext(path))
		}
		err = exportVideo(ctx, path, src, opts)
	}
	if err != nil && ctx.Err() != nil {
		err = ctx.Err()
	}
	if err != nil {
		if rmErr := os.Remove(path); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			return errors.Join(err, rmErr)
		}
	}
	return err
}

func checkFPS(fps float64) error {
	if !(fps > 0) {
		return fmt.Errorf("fps must be positive, got %g", fps)
	}
	return nil
}

func exportVideo(ctx context.Context, path string, src Source, opts ExportOptions) error {
	raster := render.NewRaster(opts.Scale)
	var (
		enc     *ffmpeg.Encoder
		buf     *image.RGBA
		cropBuf *image.RGBA
		n       int
	)
	for f, err := range seq.WithContext(ctx, src) {
		if err == nil && enc == nil {
			enc, err = startEncoder(ctx, path, raster, f, opts)
			if err != nil {
				return err
			}
		}
		if err == nil {
			pw, ph := raster.Size(f.W, f.H)
			if buf == nil || buf.Bounds().Dx() != pw || buf.Bounds().Dy() != ph {
				buf = image.NewRGBA(image.Rect(0, 0, pw, ph))
			}
			raster.Draw(buf, f)
			frame := evenCropInto(cropBuf, buf)
			if frame != buf {
				cropBuf = frame
			}
			err = enc.Write(frame)
		}
		if err != nil {
			return errors.Join(err, closeEncoder(ctx, enc))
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

func startEncoder(ctx context.Context, path string, raster *render.Raster, f *frame.Frame, opts ExportOptions) (*ffmpeg.Encoder, error) {
	w, h := raster.Size(f.W, f.H)
	if w > MaxVideoSide || h > MaxVideoSide {
		return nil, fmt.Errorf("video frame %dx%d exceeds %dpx; lower the size or scale", w, h, MaxVideoSide)
	}
	if err := ffmpeg.Require(); err != nil {
		return nil, err
	}
	return ffmpeg.NewEncoder(ctx, path, ffmpeg.EncodeOptions{Width: w &^ 1, Height: h &^ 1, FPS: opts.FPS, AudioFrom: opts.AudioFrom})
}

// closeEncoder reaps ffmpeg after a failed export. Its error is dropped when
// the context was canceled, because the kill it reports is expected.
func closeEncoder(ctx context.Context, enc *ffmpeg.Encoder) error {
	if enc == nil {
		return nil
	}
	err := enc.Close()
	if ctx.Err() != nil {
		return nil
	}
	return err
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
			if _, err := bw.WriteString("\f\n"); err != nil {
				return fmt.Errorf("write %s: %w", path, err)
			}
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
	return evenCropInto(nil, img)
}

// evenCropInto is evenCrop with an optional reusable destination for the odd
// size case. When img is already even, img is returned and dst is unused.
func evenCropInto(dst, img *image.RGBA) *image.RGBA {
	b := img.Bounds()
	w, h := b.Dx()&^1, b.Dy()&^1
	if w == b.Dx() && h == b.Dy() {
		return img
	}
	if dst == nil || dst.Bounds().Dx() != w || dst.Bounds().Dy() != h {
		dst = image.NewRGBA(image.Rect(0, 0, w, h))
	}
	for y := range h {
		copy(dst.Pix[y*dst.Stride:y*dst.Stride+w*4], img.Pix[y*img.Stride:])
	}
	return dst
}
