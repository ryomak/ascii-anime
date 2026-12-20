package scene

import (
	"testing"

	"github.com/ryomak/ascii-anime/frame"
)

func TestPlotDropsParticlesJustOffScreen(t *testing.T) {
	f := frame.New(3, 3, frame.Blank(frame.RGB{}))
	plot(f, -0.5, 1, '*', frame.Hex(0xffffff))
	plot(f, 1, -0.2, '*', frame.Hex(0xffffff))
	plot(f, 2.9, 2.9, 'o', frame.Hex(0xffffff))
	if f.At(0, 1).Ch != ' ' || f.At(1, 0).Ch != ' ' {
		t.Error("a particle left of or above the frame was drawn on its edge")
	}
	if f.At(2, 2).Ch != 'o' {
		t.Error("a particle inside the last cell was not drawn")
	}
}
