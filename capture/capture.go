// Package capture reads pixels from a browser canvas so a js/wasm sketch can
// hand the current frame to convert.Fit. Native builds compile the package and
// return ErrUnsupported.
package capture

import "errors"

// ErrUnsupported is returned by every capture call outside js/wasm.
var ErrUnsupported = errors.New("canvas capture requires GOOS=js GOARCH=wasm")

// ErrNoCanvas is returned when the selector matches no canvas, or the value is
// not a canvas with a 2D context.
var ErrNoCanvas = errors.New("no canvas to capture")
