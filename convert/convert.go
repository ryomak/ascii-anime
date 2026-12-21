// Package convert turns images and videos into ASCII frames.
// Still images are decoded in-process. Video files need ffmpeg on PATH.
package convert

import (
	"context"
	"fmt"
	"image"
	"iter"
	"math"
	"runtime"
	"sync"

	"golang.org/x/image/draw"

	"github.com/ryomak/ascii-anime/ffmpeg"
	"github.com/ryomak/ascii-anime/frame"
	"github.com/ryomak/ascii-anime/seq"
)

// Charsets ordered from dark to bright.
const (
	CharsetStandard = " .:-=+*#%@"
	CharsetDetailed = " .'`^\",:;Il!i><~+_-?][}{1)(|/tfjrxnuvczXYUJCLQ0OZmwqpdbkhao*#MW&8%B@$"
)

// Options controls how pixels map to cells.
type Options struct {
	Charset string
	// Color keeps each pixel's hue as the glyph color; otherwise glyphs are white.
	Color bool
	// BackgroundLevel is how bright the source color painted behind glyphs
	// is, from 0 (black) to 1 (full). ModeBlock ignores it, since its
	// background is the lower pixel itself.
	BackgroundLevel float64
	Invert          bool
	Mode            Mode
}

// DefaultBackgroundLevel dims backgrounds to half, so glyphs stay readable
// over the colors behind them instead of melting into a mosaic.
const DefaultBackgroundLevel = 0.5

// DefaultOptions use ModeShape: all printable ASCII glyphs matched by shape
// with two colors per cell, the most detailed result that stays ASCII.
func DefaultOptions() Options {
	return Options{Charset: CharsetStandard, Color: true, Mode: ModeShape, BackgroundLevel: DefaultBackgroundLevel}
}

// Image converts img into a frame. img must already be scaled to the grid
// size times opts.Mode.PixelsPerCell (see GridSize and Fit).
func Image(img image.Image, opts Options) *frame.Frame {
	b := img.Bounds()
	px, py := opts.Mode.PixelsPerCell()
	cols, rows := b.Dx()/px, b.Dy()/py
	ramp := []rune(opts.Charset)
	if len(ramp) == 0 {
		ramp = []rune(CharsetStandard)
	}
	f := frame.New(cols, rows, frame.Blank(frame.RGB{}))
	cellAt := func(x, y int) frame.Cell {
		switch opts.Mode {
		case ModeShape:
			return shapeCell(img, x, y, opts)
		case ModeBlock:
			return blockCell(img, x, y, opts)
		case ModeBraille:
			return brailleCell(img, x, y, opts)
		default:
			return cell(at(img, x, y), ramp, opts)
		}
	}
	// Each worker owns whole rows, so no two goroutines write the same cell.
	workers := min(rows, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for y := w; y < rows; y += workers {
				for x := range cols {
					f.Set(x, y, cellAt(x, y))
				}
			}
		})
	}
	wg.Wait()
	return f
}

func cell(c frame.RGB, ramp []rune, opts Options) frame.Cell {
	l := c.Luma()
	if opts.Invert {
		l = 1 - l
	}
	ch := ramp[min(len(ramp)-1, int(l*float64(len(ramp))))]
	fg := frame.Hex(0xffffff).Scale(0.35 + 0.65*l)
	if opts.Color {
		fg = boost(c)
	}
	bg := c.Scale(opts.BackgroundLevel)
	return frame.Cell{Ch: ch, FG: fg, BG: bg}
}

func boost(c frame.RGB) frame.RGB {
	peak := max(c.R, c.G, c.B)
	if peak == 0 {
		return c
	}
	return c.Scale(math.Min(255/float64(peak), 1.6))
}

// at reads the pixel at (x, y) relative to the image's bounds.
func at(img image.Image, x, y int) frame.RGB {
	if rgba, ok := img.(*image.RGBA); ok {
		i := rgba.PixOffset(rgba.Rect.Min.X+x, rgba.Rect.Min.Y+y)
		return frame.RGB{R: rgba.Pix[i], G: rgba.Pix[i+1], B: rgba.Pix[i+2]}
	}
	b := img.Bounds()
	r, g, bl, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
	return frame.RGB{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(bl >> 8)}
}

// GridSize picks rows for a source of srcW x srcH pixels drawn cols wide,
// correcting for cells being about twice as tall as wide. If maxRows > 0 and
// the result is taller, both dimensions shrink to fit.
func GridSize(srcW, srcH, cols, maxRows int) (int, int) {
	if srcW <= 0 || srcH <= 0 || cols <= 0 {
		return 0, 0
	}
	rows := max(1, int(math.Round(float64(cols)*float64(srcH)/float64(srcW)*0.5)))
	if maxRows > 0 && rows > maxRows {
		cols = max(1, int(math.Round(float64(cols)*float64(maxRows)/float64(rows))))
		rows = maxRows
	}
	return cols, rows
}

// Fit scales img to cols characters wide (rows capped by maxRows when > 0)
// and converts it. An *image.RGBA already at the target pixel size is
// converted in place (no scale copy).
func Fit(img image.Image, cols, maxRows int, opts Options) (*frame.Frame, error) {
	b := img.Bounds()
	w, h := GridSize(b.Dx(), b.Dy(), cols, maxRows)
	if w == 0 || h == 0 {
		return nil, fmt.Errorf("cannot fit %dx%d image into %d columns", b.Dx(), b.Dy(), cols)
	}
	px, py := opts.Mode.PixelsPerCell()
	tw, th := w*px, h*py
	if rgba, ok := img.(*image.RGBA); ok && b.Dx() == tw && b.Dy() == th {
		return Image(rgba, opts), nil
	}
	dst := image.NewRGBA(image.Rect(0, 0, tw, th))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	return Image(dst, opts), nil
}

// VideoOptions configures Video.
type VideoOptions struct {
	Options
	Cols, Rows int
	// FPS resamples the video; 0 keeps the source rate.
	FPS float64
}

// Video yields one ASCII frame per video frame. Still images (png, jpg, ...)
// are decoded in-process and yield a single frame. Other files are decoded
// with ffmpeg, which must be on PATH.
func Video(ctx context.Context, path string, opts VideoOptions) iter.Seq2[*frame.Frame, error] {
	return func(yield func(*frame.Frame, error) bool) {
		if opts.Cols <= 0 || opts.Rows <= 0 {
			yield(nil, fmt.Errorf("invalid grid %dx%d", opts.Cols, opts.Rows))
			return
		}
		px, py := opts.Mode.PixelsPerCell()
		if IsStill(path) {
			img, err := openStill(path)
			if err != nil {
				yield(nil, err)
				return
			}
			dst := image.NewRGBA(image.Rect(0, 0, opts.Cols*px, opts.Rows*py))
			draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Src, nil)
			yield(Image(dst, opts.Options), nil)
			return
		}
		decoded := ffmpeg.Decode(ctx, path, ffmpeg.DecodeOptions{Width: opts.Cols * px, Height: opts.Rows * py, FPS: opts.FPS})
		toFrame := func(img *image.RGBA) *frame.Frame { return Image(img, opts.Options) }
		for f, err := range seq.Map(decoded, toFrame) {
			if !yield(f, err) {
				return
			}
		}
	}
}
