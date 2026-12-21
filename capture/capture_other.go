//go:build !js || !wasm

package capture

import "image"

// Canvas is unavailable outside the browser. See the js/wasm build.
func Canvas(v any) (*image.RGBA, error) {
	return nil, ErrUnsupported
}

// Query is unavailable outside the browser. See the js/wasm build.
func Query(selector string) (*image.RGBA, error) {
	return nil, ErrUnsupported
}
