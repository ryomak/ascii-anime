package convert

import (
	"fmt"
	"image"
	"strings"

	"github.com/ryomak/ascii-anime/frame"
	"github.com/ryomak/ascii-anime/glyph"
)

// Mode selects how source pixels are packed into one character cell.
type Mode int

const (
	// ModeASCII maps one pixel to one glyph from the charset by brightness.
	// Prefer this (or ModeBlock) for live WASM / per-frame conversion; it is
	// much cheaper than ModeShape.
	ModeASCII Mode = iota
	// ModeShape samples 4x8 pixels per cell and picks, among all printable
	// ASCII characters, the one whose shape fits best, colored with two
	// colors: the source under the glyph's ink and the source around it.
	// Default for CLI convert quality; heavy for real-time loops.
	ModeShape
	// ModeBlock packs two pixels per cell with the upper half block "▀":
	// the glyph color is the top pixel and the background the bottom one.
	// Good live alternative when color fidelity matters more than glyphs.
	ModeBlock
	// ModeBraille packs a 2x4 grid of dots per cell with Unicode braille,
	// the finest detail, colored by the average of the cell.
	ModeBraille
)

var modeNames = []string{"ascii", "shape", "block", "braille"}

// ParseMode reads "ascii", "shape", "block" or "braille".
func ParseMode(s string) (Mode, error) {
	for i, name := range modeNames {
		if strings.EqualFold(s, name) {
			return Mode(i), nil
		}
	}
	return ModeASCII, fmt.Errorf("unknown mode %q (use %s)", s, strings.Join(modeNames, ", "))
}

func (m Mode) String() string {
	if int(m) < 0 || int(m) >= len(modeNames) {
		return fmt.Sprintf("Mode(%d)", int(m))
	}
	return modeNames[m]
}

// PixelsPerCell is how many source pixels one cell covers horizontally and
// vertically. Images passed to Image must be the grid size times this.
func (m Mode) PixelsPerCell() (int, int) {
	switch m {
	case ModeShape:
		return shapeCols, shapeRows
	case ModeBlock:
		return 1, 2
	case ModeBraille:
		return 2, 4
	default:
		return 1, 1
	}
}

func blockCell(img image.Image, x, y int, opts Options) frame.Cell {
	half := func(py int) frame.RGB {
		c := at(img, x, py)
		if opts.Invert {
			c = frame.RGB{R: 255 - c.R, G: 255 - c.G, B: 255 - c.B}
		}
		return tint(c, opts)
	}
	return frame.Cell{Ch: glyph.UpperHalfBlock, FG: half(2 * y), BG: half(2*y + 1)}
}

// brailleBits maps a dot at (column, row) inside a cell to its bit in the
// Unicode braille pattern block starting at U+2800.
var brailleBits = [4][2]rune{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}

// bayer4 is an ordered-dither threshold map, so mid-tones become dot
// patterns instead of flat on/off areas.
var bayer4 = [4][4]float64{{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5}}

func brailleCell(img image.Image, x, y int, opts Options) frame.Cell {
	var bits rune
	var r, g, b, n float64
	for row := range 4 {
		for col := range 2 {
			px, py := 2*x+col, 4*y+row
			c := at(img, px, py)
			l := c.Luma()
			if opts.Invert {
				l = 1 - l
			}
			if l > (bayer4[py%4][px%4]+0.5)/16 {
				bits |= brailleBits[row][col]
			}
			r, g, b, n = r+float64(c.R), g+float64(c.G), b+float64(c.B), n+1
		}
	}
	avg := frame.RGB{R: uint8(r / n), G: uint8(g / n), B: uint8(b / n)}
	fg := frame.Hex(0xffffff)
	if opts.Color {
		fg = boost(avg)
	}
	return frame.Cell{Ch: 0x2800 + bits, FG: fg, BG: tint(avg, opts).Scale(opts.BackgroundLevel)}
}
