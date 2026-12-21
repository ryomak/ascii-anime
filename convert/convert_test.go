package convert

import (
	"image"
	"image/color"
	"testing"

	"github.com/ryomak/ascii-anime/frame"
)

func solid(w, h int, c color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, c)
		}
	}
	return img
}

func TestImageMapsBrightnessToGlyphs(t *testing.T) {
	tests := []struct {
		name string
		c    color.Color
		opts Options
		want rune
	}{
		{"white is dense", color.White, Options{Charset: CharsetStandard}, '@'},
		{"black is blank", color.Black, Options{Charset: CharsetStandard}, ' '},
		{"invert flips", color.White, Options{Charset: CharsetStandard, Invert: true}, ' '},
		{"custom charset", color.White, Options{Charset: ".X"}, 'X'},
	}
	for _, tt := range tests {
		f := Image(solid(4, 2, tt.c), tt.opts)
		if f.W != 4 || f.H != 2 {
			t.Fatalf("%s: size %dx%d", tt.name, f.W, f.H)
		}
		if got := f.At(3, 1).Ch; got != tt.want {
			t.Errorf("%s: glyph %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestImageKeepsHue(t *testing.T) {
	f := Image(solid(1, 1, color.RGBA{R: 100, G: 0, B: 0, A: 255}), Options{Charset: CharsetStandard, Color: true})
	fg := f.At(0, 0).FG
	if fg.R <= 100 || fg.G != 0 || fg.B != 0 {
		t.Errorf("dark red should stay red and get brighter, got %+v", fg)
	}
	mono := Image(solid(1, 1, color.RGBA{R: 255, A: 255}), Options{Charset: CharsetStandard})
	if c := mono.At(0, 0).FG; c.R != c.G || c.G != c.B {
		t.Errorf("mono glyph should be gray, got %+v", c)
	}
	bg := Image(solid(1, 1, color.RGBA{R: 200, A: 255}), Options{Charset: CharsetStandard, BackgroundLevel: 0.5})
	if bg.At(0, 0).BG == (frame.RGB{}) {
		t.Error("Background option should paint the cell")
	}
}

func TestGridSize(t *testing.T) {
	tests := []struct {
		srcW, srcH, cols, maxRows int
		wantC, wantR              int
	}{
		{1920, 1080, 100, 0, 100, 28},
		{1920, 1080, 200, 20, 71, 20},
		{100, 100, 10, 0, 10, 5},
		{0, 100, 10, 0, 0, 0},
	}
	for _, tt := range tests {
		c, r := GridSize(tt.srcW, tt.srcH, tt.cols, tt.maxRows)
		if c != tt.wantC || r != tt.wantR {
			t.Errorf("GridSize(%d,%d,%d,%d) = %d,%d want %d,%d", tt.srcW, tt.srcH, tt.cols, tt.maxRows, c, r, tt.wantC, tt.wantR)
		}
	}
}

func TestFit(t *testing.T) {
	f, err := Fit(solid(200, 100, color.White), 40, 0, Options{Charset: CharsetStandard})
	if err != nil {
		t.Fatal(err)
	}
	if f.W != 40 || f.H != 10 || f.At(20, 5).Ch != '@' {
		t.Errorf("got %dx%d glyph %q", f.W, f.H, f.At(20, 5).Ch)
	}
}

func TestFitSkipsScaleWhenAlreadySized(t *testing.T) {
	// ModeBlock is 1x2 px/cell. A 20x20 RGBA at 20 cols → GridSize 20x10,
	// target pixels 20x20 — already matched, so Fit converts without scaling.
	opts := Options{Mode: ModeBlock, Color: true}
	img := solid(20, 20, color.White)
	f, err := Fit(img, 20, 0, opts)
	if err != nil {
		t.Fatal(err)
	}
	if f.W != 20 || f.H != 10 {
		t.Fatalf("size %dx%d", f.W, f.H)
	}
}
