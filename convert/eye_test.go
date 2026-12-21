package convert

import (
	"image"
	"image/color"
	"testing"
)

// A bright disk with a dark pupil is the kind of frame a p5 eye sketch
// produces. Fit must keep the grid and leave the pupil darker than the rim.
func TestFitKeepsAPupilDarkerThanTheSclera(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 160, 160))
	for y := 0; y < 160; y++ {
		for x := 0; x < 160; x++ {
			dx, dy := float64(x-80), float64(y-80)
			r2 := dx*dx + dy*dy
			c := color.RGBA{R: 18, G: 12, B: 10, A: 255}
			switch {
			case r2 < 18*18:
				c = color.RGBA{R: 8, G: 8, B: 10, A: 255}
			case r2 < 48*48:
				c = color.RGBA{R: 46, G: 92, B: 78, A: 255}
			case r2 < 74*74:
				c = color.RGBA{R: 236, G: 228, B: 214, A: 255}
			}
			img.SetRGBA(x, y, c)
		}
	}

	opts := DefaultOptions()
	opts.Mode = ModeASCII
	f, err := Fit(img, 40, 0, opts)
	if err != nil {
		t.Fatal(err)
	}
	if f.W != 40 || f.H == 0 {
		t.Fatalf("grid %dx%d", f.W, f.H)
	}
	center := f.At(f.W/2, f.H/2)
	rim := f.At(2, f.H/2)
	if center.FG.Luma() >= rim.FG.Luma() && center.BG.Luma() >= rim.BG.Luma() {
		t.Fatalf("pupil not darker than the rim: center fg %.2f bg %.2f, rim fg %.2f bg %.2f",
			center.FG.Luma(), center.BG.Luma(), rim.FG.Luma(), rim.BG.Luma())
	}
}
