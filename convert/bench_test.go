package convert

import (
	"image"
	"image/color"
	"testing"
)

func BenchmarkModes(b *testing.B) {
	const cols, rows = 200, 50
	for _, m := range []Mode{ModeASCII, ModeShape, ModeBlock, ModeBraille} {
		px, py := m.PixelsPerCell()
		img := image.NewRGBA(image.Rect(0, 0, cols*px, rows*py))
		for i := range img.Pix {
			img.Pix[i] = uint8(i * 7)
		}
		img.Set(0, 0, color.White)
		opts := DefaultOptions()
		opts.Mode = m
		b.Run(m.String(), func(b *testing.B) {
			for b.Loop() {
				Image(img, opts)
			}
		})
	}
}
