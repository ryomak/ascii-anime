package scene

import (
	"math"

	"github.com/ryomak/ascii-anime/frame"
)

// warp flies through a 3D starfield; stars stream outward from the center
// leaving colored trails.
func warp(t float64, w, h int) *frame.Frame {
	f := frame.New(w, h, frame.Blank(frame.Hex(0x02010a)))
	cx, cy := float64(w)/2, float64(h)/2
	glow(f, cx, cy, float64(w)*0.35, frame.Hex(0x1a0b3a), 1)
	const depth, speed = 8.0, 3.0
	n := max(40, w*h/12)
	for i := range n {
		angle := hash(i, 140) * math.Pi * 2
		radius := 0.1 + hash(i, 141)*1.4
		z := depth - wrap(hash(i, 142)*depth+t*speed, depth)
		hue := hash(i, 143)*360 + t*20
		for trail := range 4 {
			zt := z + float64(trail)*0.12
			if zt <= 0.05 || zt > depth {
				continue
			}
			scale := 1 / zt
			x := cx + math.Cos(angle)*radius*scale*float64(w)*0.5
			y := cy + math.Sin(angle)*radius*scale*float64(h)*0.5
			b := math.Min(1, 1.2*(1-zt/depth)) * (1 - float64(trail)*0.25)
			f.Put(int(x), int(y), pick(".:-+*@", b*b), frame.HSV(hue, 0.55, 0.25+0.75*b))
		}
	}
	return f
}
