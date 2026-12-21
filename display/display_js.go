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

// Reused across Show calls so live sketches avoid reallocating the pixel
// buffer and the JS ImageData view on every frame when the canvas size is
// unchanged.
var (
	paintPix []byte
	paintJS  js.Value // Uint8ClampedArray matching paintW x paintH
	paintOK  bool
	paintW   int
	paintH   int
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
	n := w * h * 4
	if cap(paintPix) < n {
		paintPix = make([]byte, n)
		paintOK = false
	}
	paintPix = paintPix[:n]
	rasterGrid(paintPix, w, h, f)
	if !paintOK || paintW != w || paintH != h {
		paintJS = js.Global().Get("Uint8ClampedArray").New(n)
		paintW, paintH = w, h
		paintOK = true
	}
	js.CopyBytesToJS(paintJS, paintPix)
	imgData := js.Global().Get("ImageData").New(paintJS, w, h)
	ctx.Call("putImageData", imgData, 0, 0)
	return nil
}
