package display

import (
	"github.com/ryomak/ascii-anime/frame"
	"github.com/ryomak/ascii-anime/glyph"
)

// rasterGrid paints f into pix as packed RGBA (row-major, stride width*4).
// Each cell is stretched to cover its share of width x height pixels using
// the same glyph masks as the video rasterizer.
func rasterGrid(pix []byte, width, height int, f *frame.Frame) {
	if width <= 0 || height <= 0 || f == nil || len(pix) < width*height*4 {
		return
	}
	cols, rows := max(f.W, 1), max(f.H, 1)
	for y := 0; y < f.H; y++ {
		y0 := y * height / rows
		y1 := (y + 1) * height / rows
		for x := 0; x < f.W; x++ {
			x0 := x * width / cols
			x1 := (x + 1) * width / cols
			paintCell(pix, width, x0, y0, x1, y1, f.At(x, y))
		}
	}
}

func paintCell(pix []byte, width, x0, y0, x1, y1 int, cell frame.Cell) {
	cw, ch := x1-x0, y1-y0
	if cw <= 0 || ch <= 0 {
		return
	}
	mask := glyph.Mask(cell.Ch)
	for py := range ch {
		row := (y0 + py) * width * 4
		my := 0
		if mask != nil {
			my = py * glyph.H / ch
			if my >= glyph.H {
				my = glyph.H - 1
			}
		}
		for px := range cw {
			r, g, b := cell.BG.R, cell.BG.G, cell.BG.B
			if mask != nil {
				mx := px * glyph.W / cw
				if mx >= glyph.W {
					mx = glyph.W - 1
				}
				a := mask.Pix[my*mask.Stride+mx]
				if a == 255 {
					r, g, b = cell.FG.R, cell.FG.G, cell.FG.B
				} else if a != 0 {
					r = mix8(cell.BG.R, cell.FG.R, a)
					g = mix8(cell.BG.G, cell.FG.G, a)
					b = mix8(cell.BG.B, cell.FG.B, a)
				}
			}
			i := row + (x0+px)*4
			pix[i], pix[i+1], pix[i+2], pix[i+3] = r, g, b, 255
		}
	}
}

func mix8(bg, fg, a uint8) uint8 {
	return uint8((uint32(bg)*(255-uint32(a)) + uint32(fg)*uint32(a)) / 255)
}
