package scene

import (
	"math"

	"github.com/ryomak/ascii-anime/frame"
)

func aurora(t float64, w, h int) *frame.Frame {
	horizon := max(1, int(float64(h)*0.64))
	f := gradient(w, h, frame.Hex(0x02030d), frame.Hex(0x0c1a3a))
	stars(f, t, horizon, 0.025, 31)
	for band := range 3 {
		curtain(f, t, horizon, band)
	}
	mountains(f, horizon)
	reflect(f, t, horizon)
	return f
}

// curtain draws one aurora band: vertical rays that hang from a wavy lower
// edge, green at the bottom fading to violet at the top.
func curtain(f *frame.Frame, t float64, horizon, band int) {
	seed := 40 + band*13
	H := float64(horizon)
	for x := range f.W {
		fx := float64(x)
		edge := H*(0.35+0.12*float64(band)) + (fbm1(fx*0.03+t*0.12, seed, 3)-0.5)*H*0.5
		ray := 0.3 + 1.2*math.Pow(fbm1(fx*0.55-t*(0.6+0.2*float64(band)), seed+1, 2), 1.5)
		ray *= smoothstep(0.15, 0.6, fbm1(fx*0.02-t*0.05, seed+2, 2))
		height := H * (0.25 + 0.2*fbm1(fx*0.05+t*0.2, seed+3, 2))
		for y := range horizon {
			d := edge - float64(y)
			if d < -1 || d > height {
				continue
			}
			k := ray * math.Exp(-math.Max(0, d)/height*3) * smoothstep(-1, 0.5, d)
			if k < 0.05 {
				continue
			}
			c := frame.Lerp(frame.Hex(0x3dff8f), frame.Hex(0xb34dff), d/height)
			if band == 2 {
				c = frame.Lerp(frame.Hex(0x2de2e6), frame.Hex(0xff4fa3), d/height)
			}
			cell := f.At(x, y)
			bg := cell.BG.Add(c.Scale(k * 0.5))
			f.Set(x, y, frame.Cell{Ch: pick(" .:|!", k), FG: c.Scale(0.4 + k), BG: bg})
		}
	}
}

func mountains(f *frame.Frame, horizon int) {
	H := float64(horizon)
	for x := range f.W {
		peak := smoothstep(0.3, 0.75, fbm1(float64(x)*0.03, 90, 4))
		top := int(H - (0.04+0.4*peak)*H)
		for y := max(0, top); y < horizon; y++ {
			shade := frame.Lerp(frame.Hex(0x10162a), frame.Hex(0x05070f), float64(y-top)/math.Max(1, H-float64(top)))
			ch := '#'
			if y == top {
				ch = '^'
				shade = frame.Hex(0x9aa7d9)
			}
			f.Set(x, y, frame.Cell{Ch: ch, FG: shade, BG: frame.Hex(0x070a16)})
		}
	}
}

// reflect mirrors the sky into a lake below the horizon with gentle ripples.
func reflect(f *frame.Frame, t float64, horizon int) {
	for y := horizon; y < f.H; y++ {
		src := horizon - 1 - (y - horizon)
		depth := float64(y-horizon) / math.Max(1, float64(f.H-horizon))
		for x := range f.W {
			ripple := int(math.Round(math.Sin(float64(y)*0.9+t*2.5+float64(x)*0.05) * (1 + depth*2)))
			c := f.At(min(max(x+ripple, 0), f.W-1), max(0, src))
			dim := 0.55 - 0.25*depth
			ch := c.Ch
			if ch == ' ' || hash(x, y, int(t*4)) < 0.15 {
				ch = pick(" -~", hash(x, y, 5)*0.6+pulse(t*1.5+float64(x)*0.2)*0.4)
			}
			f.Set(x, y, frame.Cell{Ch: ch, FG: frame.Lerp(c.BG, c.FG, 0.6).Scale(dim), BG: c.BG.Scale(dim)})
		}
	}
}
