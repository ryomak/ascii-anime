// Package convert turns images and videos into ASCII frames.
package convert

import (
	"context"
	"fmt"
	"image"
	"iter"
	"math"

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
	// Background paints the pixel color dimmed behind the glyph.
	Background bool
	Invert     bool
}

// DefaultOptions are tuned for dark terminals.
func DefaultOptions() Options {
	return Options{Charset: CharsetStandard, Color: true}
}

// Image converts every pixel of img into one cell. Scale the image to the
// target grid first (see GridSize).
func Image(img image.Image, opts Options) *frame.Frame {
	b := img.Bounds()
	ramp := []rune(opts.Charset)
	if len(ramp) == 0 {
		ramp = []rune(CharsetStandard)
	}
	f := frame.New(b.Dx(), b.Dy(), frame.Blank(frame.RGB{}))
	for y := range b.Dy() {
		for x := range b.Dx() {
			f.Set(x, y, cell(toRGB(img, b.Min.X+x, b.Min.Y+y), ramp, opts))
		}
	}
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
	var bg frame.RGB
	if opts.Background {
		bg = c.Scale(0.35)
	}
	return frame.Cell{Ch: ch, FG: fg, BG: bg}
}

// boost lifts dark-but-colorful pixels so their hue stays visible as a glyph.
func boost(c frame.RGB) frame.RGB {
	peak := max(c.R, c.G, c.B)
	if peak == 0 {
		return c
	}
	return c.Scale(math.Min(255/float64(peak), 1.6))
}

func toRGB(img image.Image, x, y int) frame.RGB {
	r, g, b, _ := img.At(x, y).RGBA()
	return frame.RGB{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8)}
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
// and converts it.
func Fit(img image.Image, cols, maxRows int, opts Options) (*frame.Frame, error) {
	b := img.Bounds()
	w, h := GridSize(b.Dx(), b.Dy(), cols, maxRows)
	if w == 0 || h == 0 {
		return nil, fmt.Errorf("cannot fit %dx%d image into %d columns", b.Dx(), b.Dy(), cols)
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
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

// Video decodes path with ffmpeg and yields one ASCII frame per video frame.
// Images (png, jpg, ...) work too and yield a single frame.
func Video(ctx context.Context, path string, opts VideoOptions) iter.Seq2[*frame.Frame, error] {
	return func(yield func(*frame.Frame, error) bool) {
		if opts.Cols <= 0 || opts.Rows <= 0 {
			yield(nil, fmt.Errorf("invalid grid %dx%d", opts.Cols, opts.Rows))
			return
		}
		decoded := ffmpeg.Decode(ctx, path, ffmpeg.DecodeOptions{Width: opts.Cols, Height: opts.Rows, FPS: opts.FPS})
		toFrame := func(img *image.RGBA) *frame.Frame { return Image(img, opts.Options) }
		for f, err := range seq.Map(decoded, toFrame) {
			if !yield(f, err) {
				return
			}
		}
	}
}
