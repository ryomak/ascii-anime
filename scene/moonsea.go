package scene

import (
	"math"

	"github.com/ryomak/ascii-anime/frame"
)

func moonsea(t float64, w, h int) *frame.Frame {
	horizon := max(1, int(float64(h)*0.58))
	f := gradient(w, h, frame.Hex(0x050320), frame.Hex(0x2b1a4a))
	stars(f, t, horizon, 0.03, 101)
	moonX, moonY := float64(w)*0.5, float64(horizon)*0.38
	glow(f, moonX, moonY, float64(h)*1.1, frame.Hex(0x3a2f5a), 0.9)
	disc(f, moonX, moonY, math.Max(2, float64(h)*0.14), frame.Hex(0xfff6dc))
	shootingStars(f, t, horizon)
	islands(f, horizon)
	sea(f, t, horizon, moonX)
	return f
}

// shootingStars spawns a streak every few seconds; each lives for 1.2s.
func shootingStars(f *frame.Frame, t float64, horizon int) {
	const period, life = 2.7, 1.2
	for k := range 2 {
		tt := t + float64(k)*period/2
		id := int(math.Floor(tt / period))
		age := wrap(tt, period)
		if age > life {
			continue
		}
		sx := hash(id, k, 110) * float64(f.W)
		sy := hash(id, k, 111) * float64(horizon) * 0.4
		head := age / life * float64(f.W) * 0.35
		for j := range 12 {
			d := head - float64(j)*0.9
			if d < 0 {
				break
			}
			fade := (1 - float64(j)/12) * (1 - age/life)
			x, y := int(sx+d), int(sy+d*0.35)
			f.Put(x, y, pick(".-=*", fade), frame.Lerp(f.At(x, y).BG, frame.Hex(0xfff8e0), fade))
		}
	}
}

func islands(f *frame.Frame, horizon int) {
	for x := range f.W {
		hgt := int(smoothstep(0.5, 0.8, fbm1(float64(x)*0.05, 120, 3)) * float64(horizon) * 0.22)
		for y := horizon - hgt; y < horizon; y++ {
			ch, fg := '#', frame.Hex(0x1e1740)
			if y == horizon-hgt {
				ch, fg = '^', frame.Hex(0x5a4c8a)
			}
			f.Set(x, y, frame.Cell{Ch: ch, FG: fg, BG: frame.Hex(0x120c26)})
		}
	}
}

// sea draws waves that scroll sideways and a shimmering moonlight path.
func sea(f *frame.Frame, t float64, horizon int, moonX float64) {
	for y := horizon; y < f.H; y++ {
		depth := float64(y-horizon+1) / math.Max(1, float64(f.H-horizon))
		bg := frame.Lerp(frame.Hex(0x1b1440), frame.Hex(0x05061a), depth)
		pathW := 2 + depth*float64(f.W)*0.12
		for x := range f.W {
			wave := math.Sin(float64(x)*(0.5/depth+0.2)-t*(1+depth)+float64(y)*1.7) + 0.6*math.Sin(float64(x)*0.13+t*0.7+float64(y))
			ch := pick("  .-~", wave*0.25+0.5)
			fg := frame.Lerp(frame.Hex(0x3b3a7a), frame.Hex(0x8b8fd8), wave*0.25+0.5)
			path := math.Exp(-math.Pow((float64(x)-moonX-math.Sin(t+float64(y))*depth*2)/pathW, 2))
			shimmer := path * pulse(t*5+hash(x, y, 130)*20)
			if shimmer > 0.35 {
				ch = pick("-=~*", shimmer)
			}
			f.Set(x, y, frame.Cell{Ch: ch, FG: frame.Lerp(fg, frame.Hex(0xfff3c4), shimmer), BG: bg.Add(frame.Hex(0x3a3050).Scale(path * 0.6))})
		}
	}
}
