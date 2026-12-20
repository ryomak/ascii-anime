package scene

import (
	"math"

	"github.com/ryomak/ascii-anime/frame"
)

func fireflies(t float64, w, h int) *frame.Frame {
	grassY := h - max(2, h/7)
	f := gradient(w, h, frame.Hex(0x0b0623), frame.Hex(0x0f2a2e))
	stars(f, t, h/2, 0.015, 51)
	moonX, moonY := float64(w)*0.78, float64(h)*0.2
	glow(f, moonX, moonY, float64(h)*0.9, frame.Hex(0x2a3550), 0.9)
	disc(f, moonX, moonY, math.Max(2, float64(h)*0.12), frame.Hex(0xf3ecd2))
	forest(f, grassY, 0.8, frame.Hex(0x0e1830), 61)
	forest(f, grassY, 0.55, frame.Hex(0x050a0c), 62)
	grass(f, t, grassY)
	swarm(f, t)
	return f
}

// forest draws a row of conifer silhouettes reaching up to tallness * grassY.
func forest(f *frame.Frame, grassY int, tallness float64, c frame.RGB, seed int) {
	for x := range f.W {
		trunkX := x - x%7 + 3
		if hash(trunkX, seed, 1) < 0.3 {
			continue
		}
		treeH := float64(grassY) * tallness * (0.55 + 0.45*hash(trunkX, seed))
		top := float64(grassY) - treeH
		spread := math.Abs(float64(x-trunkX)) * 2.2
		for y := max(0, int(top)); y < grassY; y++ {
			if float64(y)-top < spread {
				continue
			}
			ch := pick("%#&", hash(x, y, seed))
			if x == trunkX && y > grassY-3 {
				ch = '|'
			}
			f.Set(x, y, frame.Cell{Ch: ch, FG: c.Scale(1.3), BG: c})
		}
	}
}

func grass(f *frame.Frame, t float64, grassY int) {
	for y := grassY; y < f.H; y++ {
		for x := range f.W {
			sway := math.Sin(t*1.5 + float64(x)*0.3 + float64(y))
			ch := pick("/|\\", sway*0.5+0.5)
			if hash(x, y, 70) < 0.5 {
				ch = pick(",'\"v", hash(x, y, 71))
			}
			f.Set(x, y, frame.Cell{Ch: ch, FG: frame.Lerp(frame.Hex(0x1f4d2b), frame.Hex(0x3f8a4a), hash(x, y, 72)), BG: frame.Hex(0x061208)})
		}
	}
}

// swarm moves fireflies along smooth noise paths; each one pulses and lights
// up its surroundings.
func swarm(f *frame.Frame, t float64) {
	n := max(6, f.W*f.H/120)
	for i := range n {
		x := fbm1(t*0.08+hash(i, 80)*100, 81+i, 2) * float64(f.W) * 1.4
		y := fbm1(t*0.07+hash(i, 82)*100, 83+i, 2)*float64(f.H)*1.3 + float64(f.H)*0.15
		x, y = x-float64(f.W)*0.2, y-float64(f.H)*0.15
		b := math.Pow(pulse(t*(1.5+hash(i, 84)*2)+hash(i, 85)*9), 2)
		c := frame.Lerp(frame.Hex(0xb6ff4a), frame.Hex(0xfff27a), hash(i, 86))
		glow(f, x, y, 3+3*b, c.Scale(0.5), 0.6*b)
		f.Put(int(x), int(y), pick(".o*@", b), frame.Lerp(c.Scale(0.3), c, b))
	}
}
