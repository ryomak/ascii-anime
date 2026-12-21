//go:build js && wasm

package display

import (
	"fmt"
	"syscall/js"

	"github.com/ryomak/ascii-anime/frame"
)

const (
	cellW = 14
	cellH = 26
)

// Show paints f on the page canvas. Characters use each cell's FG and BG.
// If the page has no canvas, Show creates one sized to the grid.
func Show(f *frame.Frame) error {
	if f == nil {
		return fmt.Errorf("display: nil frame")
	}
	el, created, err := pageCanvas()
	if err != nil {
		return err
	}
	return paint(el, f, created)
}

// ShowGrid builds a frame from rows and colors and paints it with Show.
// See Grid for the array shape.
func ShowGrid(rows []string, colors [][]frame.RGB) error {
	f, err := Grid(rows, colors)
	if err != nil {
		return err
	}
	return Show(f)
}

func pageCanvas() (js.Value, bool, error) {
	doc := js.Global().Get("document")
	if doc.IsUndefined() || doc.IsNull() {
		return js.Value{}, false, fmt.Errorf("display: no document")
	}
	el := doc.Call("querySelector", "canvas")
	if !el.IsNull() && !el.IsUndefined() {
		return el, false, nil
	}
	body := doc.Get("body")
	if body.IsUndefined() || body.IsNull() {
		return js.Value{}, false, fmt.Errorf("display: no body")
	}
	el = doc.Call("createElement", "canvas")
	el.Set("id", "ascii-anime")
	body.Call("appendChild", el)
	return el, true, nil
}

func paint(el js.Value, f *frame.Frame, created bool) error {
	ctx := el.Call("getContext", "2d")
	if ctx.IsNull() || ctx.IsUndefined() {
		return fmt.Errorf("display: canvas has no 2d context")
	}
	w := el.Get("width").Int()
	h := el.Get("height").Int()
	if created || w <= 0 || h <= 0 {
		w = max(f.W, 1) * cellW
		h = max(f.H, 1) * cellH
		el.Set("width", w)
		el.Set("height", h)
	}
	cols, rows := max(f.W, 1), max(f.H, 1)
	cw := float64(w) / float64(cols)
	ch := float64(h) / float64(rows)
	ctx.Call("clearRect", 0, 0, w, h)
	ctx.Set("font", fmt.Sprintf("%.2fpx monospace", ch*0.82))
	ctx.Set("textAlign", "center")
	ctx.Set("textBaseline", "middle")
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			cell := f.At(x, y)
			px := float64(x) * cw
			py := float64(y) * ch
			ctx.Set("fillStyle", cssRGB(cell.BG))
			ctx.Call("fillRect", px, py, cw+0.5, ch+0.5)
			if cell.Ch == 0 || cell.Ch == ' ' {
				continue
			}
			ctx.Set("fillStyle", cssRGB(cell.FG))
			ctx.Call("fillText", string(cell.Ch), px+cw/2, py+ch/2)
		}
	}
	return nil
}

func cssRGB(c frame.RGB) string {
	return fmt.Sprintf("rgb(%d,%d,%d)", c.R, c.G, c.B)
}
