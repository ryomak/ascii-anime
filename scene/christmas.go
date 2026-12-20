package scene

import (
	"math"

	"github.com/ryomak/ascii-anime/frame"
)

var ornamentColors = []frame.RGB{
	frame.Hex(0xff3b3b), frame.Hex(0xffd23f), frame.Hex(0x3fa9ff),
	frame.Hex(0xff6ad5), frame.Hex(0xb46bff), frame.Hex(0xffffff),
}

func christmas(t float64, w, h int) *frame.Frame {
	groundY := h - max(2, h/8)
	f := gradient(w, h, frame.Hex(0x050a1f), frame.Hex(0x1a2350))
	stars(f, t, groundY, 0.02, 11)
	snowGround(f, t, groundY)

	treeH := max(3, int(float64(groundY)*0.78))
	cx, top := w/2, groundY-treeH-1
	glow(f, float64(cx), float64(top+treeH/2), float64(treeH)*1.3, frame.Hex(0x1d3b2a), 0.6)
	tree(f, t, cx, top+1, treeH-2)
	trunk(f, cx, top+treeH-1, groundY)
	treeStar(f, t, cx, top)
	presents(f, cx, groundY)
	snowfall(f, t)
	greeting(f, t, groundY)
	return f
}

func snowGround(f *frame.Frame, t float64, groundY int) {
	for y := groundY; y < f.H; y++ {
		depth := float64(y-groundY) / math.Max(1, float64(f.H-groundY))
		bg := frame.Lerp(frame.Hex(0xc9d6ff), frame.Hex(0x7d8cc4), depth)
		for x := range f.W {
			sparkle := hash(x, y, 3) < 0.04 && pulse(t*4+hash(x, y, 4)*9) > 0.8
			ch, fg := pick(" .,", hash(x, y, 5)), bg.Scale(0.85)
			if sparkle {
				ch, fg = '*', frame.Hex(0xffffff)
			}
			f.Set(x, y, frame.Cell{Ch: ch, FG: fg, BG: bg})
		}
	}
}

// tree draws a three-tier fir whose leaves twinkle with ornaments and a
// chasing garland of lights.
func tree(f *frame.Frame, t float64, cx, top, height int) {
	tiers := 3
	for r := range height {
		tier := r * tiers / max(1, height)
		inTier := float64(r-tier*height/tiers) / math.Max(1, float64(height/tiers))
		half := int(float64(r)*0.55 + inTier*float64(height)*0.18 - float64(tier)*1.5)
		half = max(half, r/3)
		y := top + r
		for dx := -half; dx <= half; dx++ {
			f.Put(cx+dx, y, leaf(dx, half), frame.Lerp(frame.Hex(0x0b6b2e), frame.Hex(0x3fbf5f), hash(dx, y, 7)))
			ornament(f, t, cx+dx, y, dx, half)
		}
		garland(f, t, cx, y, half)
	}
}

func leaf(dx, half int) rune {
	switch dx {
	case -half:
		return '/'
	case half:
		return '\\'
	default:
		return pick("^^*", hash(dx, half, 8))
	}
}

func ornament(f *frame.Frame, t float64, x, y, dx, half int) {
	if dx == -half || dx == half || hash(x, y, 9) > 0.09 {
		return
	}
	c := ornamentColors[int(hash(x, y, 10)*float64(len(ornamentColors)))]
	b := pulse(t*3 + hash(x, y, 11)*math.Pi*2)
	f.Put(x, y, pick("oO@", hash(x, y, 12)), frame.Lerp(c.Scale(0.35), c, b))
	f.SetBG(x, y, f.At(x, y).BG.Add(c.Scale(0.15*b)))
}

// garland is a diagonal string of lights whose brightness chases along it.
func garland(f *frame.Frame, t float64, cx, y, half int) {
	for i := 1; i < 6; i++ {
		x := cx - half + int(wrap(float64(y*3+i*7), float64(2*half+1)))
		if (y+i)%4 != 0 {
			continue
		}
		b := pulse(float64(x+y)*0.6 - t*6)
		f.Put(x, y, '.', frame.Lerp(frame.Hex(0x6b5a1a), frame.Hex(0xffe9a0), b))
	}
}

func trunk(f *frame.Frame, cx, from, groundY int) {
	for y := from; y < groundY+1; y++ {
		for dx := -1; dx <= 1; dx++ {
			f.Put(cx+dx, y, '#', frame.Hex(0x7a4a23))
		}
	}
}

func treeStar(f *frame.Frame, t float64, cx, top int) {
	b := pulse(t * 2.5)
	c := frame.Lerp(frame.Hex(0xffb000), frame.Hex(0xfff7c2), b)
	glow(f, float64(cx), float64(top), 7+3*b, frame.Hex(0x6b5200), 0.8)
	f.Put(cx, top, '*', c)
	f.Put(cx-1, top, '-', c.Scale(0.8))
	f.Put(cx+1, top, '-', c.Scale(0.8))
	f.Put(cx-1, top-1, '\\', c.Scale(0.7))
	f.Put(cx, top-1, '|', c.Scale(0.7))
	f.Put(cx+1, top-1, '/', c.Scale(0.7))
}

func presents(f *frame.Frame, cx, groundY int) {
	boxes := []struct {
		dx, w int
		c     frame.RGB
	}{{-9, 5, frame.Hex(0xd7263d)}, {-4, 3, frame.Hex(0x1b998b)}, {4, 4, frame.Hex(0x2e86de)}, {8, 3, frame.Hex(0xf9c80e)}}
	for _, b := range boxes {
		for dx := range b.w {
			ch := '='
			if dx == b.w/2 {
				ch = '+'
			}
			f.Set(cx+b.dx+dx, groundY, frame.Cell{Ch: ch, FG: frame.Hex(0xfff2b3), BG: b.c})
		}
	}
}

func snowfall(f *frame.Frame, t float64) {
	n := f.W * f.H / 22
	for i := range n {
		speed := 2 + hash(i, 21)*5
		x := hash(i, 22)*float64(f.W) + math.Sin(t*(0.5+hash(i, 23))+hash(i, 24)*6)*1.5
		y := wrap(hash(i, 25)*float64(f.H)+t*speed, float64(f.H))
		near := hash(i, 26)
		f.Put(int(x), int(y), pick(".+*o", near), frame.Lerp(frame.Hex(0x8090c0), frame.Hex(0xffffff), near))
	}
}

func greeting(f *frame.Frame, t float64, groundY int) {
	msg := "~ Merry Christmas ~"
	y := min(f.H-1, groundY+max(1, (f.H-groundY)/2))
	f.Text((f.W-len(msg))/2, y, msg, func(i int) frame.RGB {
		return frame.HSV(float64(i)*18-t*90, 0.75, 1)
	})
}
