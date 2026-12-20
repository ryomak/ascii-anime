package render

import (
	"image"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"github.com/ryomak/ascii-anime/frame"
)

// Raster draws frames into RGBA images with a fixed 7x13 bitmap font.
// Each cell becomes CellW*Scale x CellH*Scale pixels.
type Raster struct {
	Scale  int
	glyphs map[rune]*image.Alpha
}

const (
	// CellW and CellH are the unscaled pixel size of one character cell.
	CellW = 7
	CellH = 13
)

// NewRaster returns a rasterizer; scale below 1 is treated as 1.
func NewRaster(scale int) *Raster {
	return &Raster{Scale: max(1, scale), glyphs: map[rune]*image.Alpha{}}
}

// Size returns the pixel dimensions of a w x h frame.
func (r *Raster) Size(w, h int) (int, int) {
	return w * CellW * r.Scale, h * CellH * r.Scale
}

// Image renders f into a new RGBA image.
func (r *Raster) Image(f *frame.Frame) *image.RGBA {
	pw, ph := r.Size(f.W, f.H)
	img := image.NewRGBA(image.Rect(0, 0, pw, ph))
	for y := range f.H {
		for x := range f.W {
			r.drawCell(img, x*CellW*r.Scale, y*CellH*r.Scale, f.At(x, y))
		}
	}
	return img
}

func (r *Raster) drawCell(img *image.RGBA, ox, oy int, c frame.Cell) {
	mask := r.glyph(c.Ch)
	s := r.Scale
	for py := range CellH * s {
		row := img.Pix[(oy+py)*img.Stride+ox*4:]
		for px := range CellW * s {
			a := uint32(0)
			if mask != nil {
				a = uint32(mask.Pix[(py/s)*mask.Stride+px/s])
			}
			mix := func(bg, fg uint8) uint8 { return uint8((uint32(bg)*(255-a) + uint32(fg)*a) / 255) }
			i := px * 4
			row[i], row[i+1], row[i+2], row[i+3] = mix(c.BG.R, c.FG.R), mix(c.BG.G, c.FG.G), mix(c.BG.B, c.FG.B), 255
		}
	}
}

// glyph returns the coverage mask for ch, or nil for blanks.
func (r *Raster) glyph(ch rune) *image.Alpha {
	if ch == ' ' || ch == 0 {
		return nil
	}
	if g, ok := r.glyphs[ch]; ok {
		return g
	}
	face := basicfont.Face7x13
	g := image.NewAlpha(image.Rect(0, 0, CellW, CellH))
	d := font.Drawer{Dst: g, Src: image.Opaque, Face: face, Dot: fixed.P(0, face.Ascent)}
	d.DrawString(string(ch))
	r.glyphs[ch] = g
	return g
}
