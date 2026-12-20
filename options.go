package asciianime

import (
	"io"
	"os"
	"time"

	"golang.org/x/term"

	"github.com/ryomak/ascii-anime/convert"
)

// Option customizes Play, Render and Convert.
type Option func(*config)

type config struct {
	width, height int
	fps           float64
	duration      time.Duration
	scale         int
	convert       convert.Options
	noAudio       bool
	out           io.Writer
	progress      ProgressFunc
}

func newConfig(opts []Option) config {
	c := config{scale: 1, convert: convert.DefaultOptions(), out: os.Stdout}
	for _, o := range opts {
		o(&c)
	}
	return c
}

// WithSize sets the grid size in characters. For Convert, w is the width and
// h caps the height (the aspect ratio of the source is kept).
func WithSize(w, h int) Option { return func(c *config) { c.width, c.height = w, h } }

// WithFPS sets the frame rate.
func WithFPS(fps float64) Option { return func(c *config) { c.fps = fps } }

// WithDuration limits how long a scene plays or renders.
func WithDuration(d time.Duration) Option { return func(c *config) { c.duration = d } }

// WithScale enlarges each character cell in video output.
func WithScale(n int) Option { return func(c *config) { c.scale = n } }

// WithCharset sets the dark-to-bright glyph ramp used by Convert.
func WithCharset(s string) Option { return func(c *config) { c.convert.Charset = s } }

// WithMode sets how Convert packs pixels into characters.
func WithMode(m convert.Mode) Option { return func(c *config) { c.convert.Mode = m } }

// WithMono makes Convert draw white glyphs instead of source colors.
func WithMono() Option { return func(c *config) { c.convert.Color = false } }

// WithInvert inverts brightness in Convert, for light backgrounds.
func WithInvert() Option { return func(c *config) { c.convert.Invert = true } }

// WithBackgroundLevel sets how bright Convert paints source colors behind
// glyphs, from 0 (black) to 1 (full). The default is 0.5.
func WithBackgroundLevel(v float64) Option { return func(c *config) { c.convert.BackgroundLevel = v } }

// WithoutAudio stops Convert from copying the input's audio track.
func WithoutAudio() Option { return func(c *config) { c.noAudio = true } }

// WithOutput sets where terminal output goes (default os.Stdout).
func WithOutput(w io.Writer) Option { return func(c *config) { c.out = w } }

// ProgressFunc receives the number of frames written so far and the
// expected total, which is 0 when the length of the source is unknown.
type ProgressFunc func(done, total int)

// WithProgress registers a callback run after each exported frame.
func WithProgress(fn ProgressFunc) Option { return func(c *config) { c.progress = fn } }

// terminalSize reports the size of w when it is a terminal, keeping the last
// row free so the screen never scrolls.
func terminalSize(w io.Writer) (int, int, bool) {
	f, ok := w.(*os.File)
	if !ok {
		return 0, 0, false
	}
	tw, th, err := term.GetSize(int(f.Fd()))
	if err != nil || tw <= 0 || th <= 1 {
		return 0, 0, false
	}
	return tw, th - 1, true
}

func or[T comparable](v, fallback T) T {
	var zero T
	if v == zero {
		return fallback
	}
	return v
}
