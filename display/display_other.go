//go:build !js || !wasm

package display

import "github.com/ryomak/ascii-anime/frame"

// Show is unavailable outside the browser. See the js/wasm build.
func Show(f *frame.Frame) error {
	if f == nil {
		return ErrUnsupported
	}
	return ErrUnsupported
}

// ShowGrid is unavailable outside the browser. See the js/wasm build.
func ShowGrid(rows []string, colors [][]frame.RGB) error {
	if _, err := Grid(rows, colors); err != nil {
		return err
	}
	return ErrUnsupported
}
