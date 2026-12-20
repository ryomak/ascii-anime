// Package glyph provides the coverage masks of the characters ascii-anime
// draws. The video rasterizer paints them and the converter matches source
// pixels against them, so both agree on what each character looks like.
package glyph

import (
	"image"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// W and H are the pixel size of one character cell.
const (
	W = 7
	H = 13
)

// UpperHalfBlock is "▀"; it is drawn as a solid top half.
const UpperHalfBlock = '▀'

const brailleBase, brailleEnd = 0x2800, 0x28ff

var cache sync.Map // rune -> *image.Alpha

// Mask returns the W x H coverage of ch, or nil for a blank cell. Besides
// the bitmap font it draws "▀" and the braille patterns itself, since the
// font lacks them.
func Mask(ch rune) *image.Alpha {
	if ch == ' ' || ch == 0 || ch == brailleBase {
		return nil
	}
	if m, ok := cache.Load(ch); ok {
		return m.(*image.Alpha)
	}
	m := draw(ch)
	cache.Store(ch, m)
	return m
}

func draw(ch rune) *image.Alpha {
	m := image.NewAlpha(image.Rect(0, 0, W, H))
	switch {
	case ch == UpperHalfBlock:
		fill(m, 0, 0, W, (H+1)/2)
	case ch > brailleBase && ch <= brailleEnd:
		drawBraille(m, ch-brailleBase)
	default:
		face := basicfont.Face7x13
		d := font.Drawer{Dst: m, Src: image.Opaque, Face: face, Dot: fixed.P(0, face.Ascent)}
		d.DrawString(string(ch))
	}
	return m
}

// brailleDots lists (bit, column, row) for the 8 dots of a braille cell.
var brailleDots = [8][3]int{{0x01, 0, 0}, {0x02, 0, 1}, {0x04, 0, 2}, {0x08, 1, 0}, {0x10, 1, 1}, {0x20, 1, 2}, {0x40, 0, 3}, {0x80, 1, 3}}

func drawBraille(m *image.Alpha, bits rune) {
	for _, d := range brailleDots {
		if int(bits)&d[0] != 0 {
			x, y := 1+d[1]*3, 1+d[2]*3
			fill(m, x, y, x+2, y+2)
		}
	}
}

func fill(m *image.Alpha, x0, y0, x1, y1 int) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			m.Pix[y*m.Stride+x] = 255
		}
	}
}

// Coverage averages the mask of ch over a cols x rows grid, returning values
// in [0, 1] row by row. Blank cells yield all zeros.
func Coverage(ch rune, cols, rows int) []float64 {
	out := make([]float64, cols*rows)
	m := Mask(ch)
	if m == nil {
		return out
	}
	for y := range H {
		for x := range W {
			out[(y*rows/H)*cols+x*cols/W] += float64(m.Pix[y*m.Stride+x]) / 255
		}
	}
	for i := range out {
		cx, cy := i%cols, i/cols
		area := float64(span(cx, cols, W) * span(cy, rows, H))
		out[i] /= area
	}
	return out
}

// span counts the source pixels that fall into bucket i of n over size.
func span(i, n, size int) int {
	c := 0
	for p := range size {
		if p*n/size == i {
			c++
		}
	}
	return c
}
