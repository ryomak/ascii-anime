package scene

import (
	"math"

	"github.com/ryomak/ascii-anime/frame"
)

func gradient(w, h int, top, bottom frame.RGB) *frame.Frame {
	f := frame.New(w, h, frame.Blank(top))
	for y := range h {
		bg := frame.Lerp(top, bottom, float64(y)/math.Max(1, float64(h-1)))
		for x := range w {
			f.SetBG(x, y, bg)
		}
	}
	return f
}

func stars(f *frame.Frame, t float64, maxY int, density float64, seed int) {
	n := int(float64(f.W*maxY) * density)
	for i := range n {
		x := int(hash(i, seed, 1) * float64(f.W))
		y := int(hash(i, seed, 2) * float64(maxY))
		tw := pulse(t*(1+hash(i, seed, 3)*3) + hash(i, seed, 4)*math.Pi*2)
		ch := pick(".'+*", tw*hash(i, seed, 5))
		tint := frame.Lerp(frame.Hex(0x9fb8ff), frame.Hex(0xfff4d6), hash(i, seed, 6))
		f.Put(x, y, ch, frame.Lerp(f.At(x, y).BG, tint, 0.3+0.7*tw))
	}
}

// glow brightens backgrounds around (cx, cy) with a radial falloff. Cells are
// about twice as tall as wide, so the y distance is doubled.
func glow(f *frame.Frame, cx, cy, radius float64, c frame.RGB, strength float64) {
	for y := int(cy - radius/2 - 1); y <= int(cy+radius/2+1); y++ {
		for x := int(cx - radius - 1); x <= int(cx+radius+1); x++ {
			d := math.Hypot(float64(x)-cx, (float64(y)-cy)*2) / radius
			if d >= 1 || !f.In(x, y) {
				continue
			}
			k := (1 - d) * (1 - d) * strength
			f.SetBG(x, y, f.At(x, y).BG.Add(c.Scale(k)))
		}
	}
}

func disc(f *frame.Frame, cx, cy, r float64, c frame.RGB) {
	for y := int(cy - r/2 - 1); y <= int(cy+r/2+1); y++ {
		for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
			d := math.Hypot(float64(x)-cx, (float64(y)-cy)*2) / r
			if d > 1 {
				continue
			}
			crater := hash(x, y, 77) < 0.18
			ch := '@'
			if crater {
				ch = 'O'
			}
			shade := 1 - 0.25*d
			f.Set(x, y, frame.Cell{Ch: ch, FG: c.Scale(shade), BG: c.Scale(shade * 0.85)})
		}
	}
}

// plot draws at continuous coordinates, flooring so that particles slightly
// left of or above the frame stay hidden instead of piling up at 0.
func plot(f *frame.Frame, x, y float64, ch rune, fg frame.RGB) {
	f.Put(int(math.Floor(x)), int(math.Floor(y)), ch, fg)
}
