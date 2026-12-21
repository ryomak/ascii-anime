package display

import (
	"testing"

	"github.com/ryomak/ascii-anime/frame"
	"github.com/ryomak/ascii-anime/glyph"
)

func TestRasterGridFillsBackground(t *testing.T) {
	f := frame.New(2, 1, frame.Blank(frame.RGB{R: 10, G: 20, B: 30}))
	pix := make([]byte, 4*2*4) // 4x2 canvas for 2x1 cells → 2x2 px each
	rasterGrid(pix, 4, 2, f)
	for i := 0; i < len(pix); i += 4 {
		if pix[i] != 10 || pix[i+1] != 20 || pix[i+2] != 30 || pix[i+3] != 255 {
			t.Fatalf("pixel %d = %v, want BG", i/4, pix[i:i+4])
		}
	}
}

func TestRasterGridStampsGlyph(t *testing.T) {
	fg := frame.RGB{R: 255, G: 0, B: 0}
	bg := frame.RGB{R: 0, G: 0, B: 0}
	f := frame.New(1, 1, frame.Cell{Ch: '@', FG: fg, BG: bg})
	w, h := glyph.W*2, glyph.H*2
	pix := make([]byte, w*h*4)
	rasterGrid(pix, w, h, f)

	mask := glyph.Mask('@')
	var sawFG, sawBG bool
	for py := range h {
		for px := range w {
			i := (py*w + px) * 4
			mx, my := px*glyph.W/w, py*glyph.H/h
			a := mask.Pix[my*mask.Stride+mx]
			if a == 255 {
				sawFG = true
				if pix[i] != fg.R || pix[i+1] != fg.G || pix[i+2] != fg.B {
					t.Fatalf("ink pixel (%d,%d) = %v", px, py, pix[i:i+4])
				}
			} else if a == 0 {
				sawBG = true
				if pix[i] != bg.R || pix[i+1] != bg.G || pix[i+2] != bg.B {
					t.Fatalf("bg pixel (%d,%d) = %v", px, py, pix[i:i+4])
				}
			}
		}
	}
	if !sawFG || !sawBG {
		t.Fatalf("expected both FG and BG pixels, sawFG=%v sawBG=%v", sawFG, sawBG)
	}
}
