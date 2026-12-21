package render

import (
	"image"

	"github.com/ryomak/ascii-anime/frame"
	"github.com/ryomak/ascii-anime/glyph"
)

// Raster draws frames into RGBA images with the masks from package glyph.
// Each cell becomes CellW*Scale x CellH*Scale pixels.
type Raster struct {
	Scale int
}

const (
	// CellW and CellH are the unscaled pixel size of one character cell.
	CellW = glyph.W
	CellH = glyph.H
)

// NewRaster returns a rasterizer; scale below 1 is treated as 1.
func NewRaster(scale int) *Raster {
	return &Raster{Scale: max(1, scale)}
}

// Size returns the pixel dimensions of a w x h frame.
func (r *Raster) Size(w, h int) (int, int) {
	return w * CellW * r.Scale, h * CellH * r.Scale
}

// Image renders f into a new RGBA image.
func (r *Raster) Image(f *frame.Frame) *image.RGBA {
	pw, ph := r.Size(f.W, f.H)
	img := image.NewRGBA(image.Rect(0, 0, pw, ph))
	r.Draw(img, f)
	return img
}

// Draw paints f into dst. dst must be exactly Size(f.W, f.H) pixels; on a
// size mismatch Draw is a no-op. Callers that export many frames can reuse
// one buffer across Draw calls to avoid per-frame allocations.
func (r *Raster) Draw(dst *image.RGBA, f *frame.Frame) {
	if dst == nil || f == nil {
		return
	}
	pw, ph := r.Size(f.W, f.H)
	if dst.Bounds().Dx() != pw || dst.Bounds().Dy() != ph {
		return
	}
	for y := range f.H {
		for x := range f.W {
			r.drawCell(dst, x*CellW*r.Scale, y*CellH*r.Scale, f.At(x, y))
		}
	}
}

func (r *Raster) drawCell(img *image.RGBA, ox, oy int, c frame.Cell) {
	mask := glyph.Mask(c.Ch)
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
