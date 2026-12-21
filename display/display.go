// Package display draws a character grid in the browser.
//
// A sketch passes a *frame.Frame, or a character array and colors, and the
// page paints it on a canvas. Native builds compile the package and return
// ErrUnsupported.
package display

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/ryomak/ascii-anime/frame"
)

// ErrUnsupported is returned by every display call outside js/wasm.
var ErrUnsupported = errors.New("browser display requires GOOS=js GOARCH=wasm")

// Grid builds a frame from character rows and per-cell foreground colors.
// colors[y][x] paints rows[y] at that rune. A nil colors slice paints every
// glyph white. Backgrounds are black. Every row must have the same number of
// runes, and colors, when set, must match that grid.
func Grid(rows []string, colors [][]frame.RGB) (*frame.Frame, error) {
	if len(rows) == 0 {
		return nil, errors.New("display: empty grid")
	}
	w := utf8.RuneCountInString(rows[0])
	if w == 0 {
		return nil, errors.New("display: empty row")
	}
	h := len(rows)
	if colors != nil {
		if len(colors) != h {
			return nil, fmt.Errorf("display: %d color rows, want %d", len(colors), h)
		}
	}
	f := frame.New(w, h, frame.Blank(frame.RGB{}))
	white := frame.RGB{R: 255, G: 255, B: 255}
	for y, row := range rows {
		runes := []rune(row)
		if len(runes) != w {
			return nil, fmt.Errorf("display: row %d has %d runes, want %d", y, len(runes), w)
		}
		if colors != nil && len(colors[y]) != w {
			return nil, fmt.Errorf("display: color row %d has %d colors, want %d", y, len(colors[y]), w)
		}
		for x, ch := range runes {
			fg := white
			if colors != nil {
				fg = colors[y][x]
			}
			f.Set(x, y, frame.Cell{Ch: ch, FG: fg})
		}
	}
	return f, nil
}
