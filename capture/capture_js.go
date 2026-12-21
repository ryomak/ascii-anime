//go:build js && wasm

package capture

import (
	"fmt"
	"image"
	"syscall/js"
)

// Canvas copies the current pixels of a canvas element or a p5 canvas wrapper
// (an object with an "elt" canvas). The copy is independent of later draws.
func Canvas(v js.Value) (*image.RGBA, error) {
	el, err := canvasElement(v)
	if err != nil {
		return nil, err
	}
	w := el.Get("width").Int()
	h := el.Get("height").Int()
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("canvas size %dx%d", w, h)
	}
	ctx := el.Call("getContext", "2d")
	if ctx.IsNull() || ctx.IsUndefined() {
		return nil, fmt.Errorf("%w: canvas has no 2d context", ErrNoCanvas)
	}
	data := ctx.Call("getImageData", 0, 0, w, h).Get("data")
	n := data.Get("length").Int()
	if n != w*h*4 {
		return nil, fmt.Errorf("canvas pixels: got %d bytes, want %d", n, w*h*4)
	}
	buf := make([]byte, n)
	js.CopyBytesToGo(buf, data)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	copy(img.Pix, buf)
	return img, nil
}

// Query captures the first canvas matched by a CSS selector. A p5 sketch can
// pass "canvas" after CreateCanvas.
func Query(selector string) (*image.RGBA, error) {
	el := js.Global().Get("document").Call("querySelector", selector)
	return Canvas(el)
}

func canvasElement(v js.Value) (js.Value, error) {
	if v.IsNull() || v.IsUndefined() {
		return js.Value{}, ErrNoCanvas
	}
	if tag := v.Get("tagName"); tag.Type() == js.TypeString && tag.String() == "CANVAS" {
		return v, nil
	}
	if elt := v.Get("elt"); !elt.IsUndefined() && !elt.IsNull() {
		return canvasElement(elt)
	}
	return js.Value{}, fmt.Errorf("%w: value is not a canvas", ErrNoCanvas)
}
