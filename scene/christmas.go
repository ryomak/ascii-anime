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

	treeH := max(3, int(float64(groundY)*0.8))
	tr := newXmasTree(w/2, groundY-treeH, treeH-max(1, treeH/14))
	glow(f, float64(tr.cx), float64(tr.top+treeH/2), float64(treeH)*1.3, frame.Hex(0x1d3b2a), 0.6)
	tr.trunk(f, groundY)
	tr.draw(f, t)
	tr.star(f, t)
	tr.presents(f, groundY)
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

func snowfall(f *frame.Frame, t float64) {
	n := f.W * f.H / 22
	for i := range n {
		speed := 2 + hash(i, 21)*5
		x := hash(i, 22)*float64(f.W) + math.Sin(t*(0.5+hash(i, 23))+hash(i, 24)*6)*1.5
		y := wrap(hash(i, 25)*float64(f.H)+t*speed, float64(f.H))
		near := hash(i, 26)
		plot(f, x, y, pick("..+*o", near*near), frame.Lerp(frame.Hex(0x8090c0), frame.Hex(0xffffff), near))
	}
}

func greeting(f *frame.Frame, t float64, groundY int) {
	msg := "~ Merry Christmas ~"
	y := min(f.H-1, groundY+max(1, (f.H-groundY)/2))
	f.Text((f.W-len(msg))/2, y, msg, func(i int) frame.RGB {
		return frame.HSV(float64(i)*18-t*90, 0.75, 1)
	})
}
