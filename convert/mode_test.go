package convert

import (
	"image"
	"image/color"
	"testing"

	"github.com/ryomak/ascii-anime/frame"
	"github.com/ryomak/ascii-anime/glyph"
)

func paint(w, h int, fn func(x, y int) color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, fn(x, y))
		}
	}
	return img
}

func TestParseMode(t *testing.T) {
	for _, m := range []Mode{ModeASCII, ModeShape, ModeBlock, ModeBraille} {
		got, err := ParseMode(m.String())
		if err != nil || got != m {
			t.Errorf("ParseMode(%q) = %v, %v", m.String(), got, err)
		}
	}
	if _, err := ParseMode("sixel"); err == nil {
		t.Error("ParseMode accepted an unknown mode")
	}
}

func TestBlockPacksTwoPixelsPerCell(t *testing.T) {
	red, blue := color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}
	img := paint(1, 2, func(_, y int) color.Color { return map[int]color.Color{0: red, 1: blue}[y] })
	f := Image(img, Options{Mode: ModeBlock, Color: true})
	want := frame.Cell{Ch: glyph.UpperHalfBlock, FG: frame.Hex(0xff0000), BG: frame.Hex(0x0000ff)}
	if f.W != 1 || f.H != 1 || f.At(0, 0) != want {
		t.Fatalf("got %dx%d %+v", f.W, f.H, f.At(0, 0))
	}
}

func TestBrailleDots(t *testing.T) {
	white := Image(paint(2, 4, func(int, int) color.Color { return color.White }), Options{Mode: ModeBraille})
	black := Image(paint(2, 4, func(int, int) color.Color { return color.Black }), Options{Mode: ModeBraille})
	if white.At(0, 0).Ch != '⣿' || black.At(0, 0).Ch != '⠀' {
		t.Fatalf("white %q black %q, want ⣿ and blank braille", white.At(0, 0).Ch, black.At(0, 0).Ch)
	}
	leftOnly := Image(paint(2, 4, func(x, _ int) color.Color {
		if x == 0 {
			return color.White
		}
		return color.Black
	}), Options{Mode: ModeBraille})
	if got := leftOnly.At(0, 0).Ch; got != '⡇' {
		t.Errorf("left column lit = %q, want ⡇", got)
	}
}

func TestShapeFollowsEdgesWithTwoColors(t *testing.T) {
	// A vertical white bar on the left of each 4x8 cell over dark red.
	img := paint(4, 8, func(x, _ int) color.Color {
		if x < 2 {
			return color.White
		}
		return color.RGBA{R: 120, A: 255}
	})
	c := Image(img, Options{Mode: ModeShape, Color: true, BackgroundLevel: 0.5}).At(0, 0)
	cov := glyph.Coverage(c.Ch, 4, 8)
	left, right := 0.0, 0.0
	for i, v := range cov {
		if i%4 < 2 {
			left += v
		} else {
			right += v
		}
	}
	if left <= right {
		t.Errorf("glyph %q puts its ink on the right; the bright edge is on the left", c.Ch)
	}
	if c.FG.Luma() <= c.BG.Luma() || c.BG.R <= c.BG.G {
		t.Errorf("ink should take the white and background the red: fg %+v bg %+v", c.FG, c.BG)
	}
}

func TestShapeFlatAreasStayASCII(t *testing.T) {
	gray := Image(paint(8, 8, func(int, int) color.Color { return color.Gray{Y: 160} }), DefaultOptions())
	for x := range gray.W {
		for y := range gray.H {
			if ch := gray.At(x, y).Ch; ch < 0x20 || ch > 0x7e {
				t.Fatalf("non-ASCII %q in shape mode", ch)
			}
		}
	}
}

func TestFitUsesModeResolution(t *testing.T) {
	for _, m := range []Mode{ModeASCII, ModeShape, ModeBlock, ModeBraille} {
		f, err := Fit(solid(200, 100, color.White), 40, 0, Options{Mode: m, Charset: CharsetStandard})
		if err != nil {
			t.Fatal(err)
		}
		if f.W != 40 || f.H != 10 {
			t.Errorf("%v: grid %dx%d, want 40x10", m, f.W, f.H)
		}
	}
}

func TestBackgroundLevel(t *testing.T) {
	orange := paint(4, 8, func(int, int) color.Color { return color.RGBA{R: 200, G: 100, A: 255} })
	for _, m := range []Mode{ModeASCII, ModeShape, ModeBraille} {
		for _, tt := range []struct {
			level float64
			want  frame.RGB
		}{{0, frame.RGB{}}, {0.5, frame.RGB{R: 100, G: 50}}, {1, frame.RGB{R: 200, G: 100}}} {
			px, py := m.PixelsPerCell()
			img := paint(px, py, func(x, y int) color.Color { return orange.At(x, y) })
			got := Image(img, Options{Mode: m, Color: true, Charset: CharsetStandard, BackgroundLevel: tt.level}).At(0, 0).BG
			if got != tt.want {
				t.Errorf("%v level %g: bg %+v, want %+v", m, tt.level, got, tt.want)
			}
		}
	}
}
