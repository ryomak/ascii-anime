package scene

import (
	"math"

	"github.com/ryomak/ascii-anime/frame"
)

// xmasTree describes a fir standing on the ground. Every part scales with
// height, so larger grids get more tiers and finer detail instead of the
// same small tree.
type xmasTree struct {
	cx, top, height int
	tiers           int
}

func newXmasTree(cx, top, height int) xmasTree {
	return xmasTree{cx: cx, top: top, height: height, tiers: max(3, height/9)}
}

// shape returns the half width of row r and how far down its tier the row
// is (0 at the tier's tip, 1 at its lowest branches).
func (tr xmasTree) shape(r int) (half int, v float64) {
	tierRows := float64(tr.height) / float64(tr.tiers)
	tier := min(tr.tiers-1, int(float64(r)/tierRows))
	v = (float64(r) - float64(tier)*tierRows) / math.Max(1, tierRows)
	outline := float64(r)*0.62 + v*tierRows*0.55 - float64(tier)*0.5
	return max(int(outline), r/3), v
}

func (tr xmasTree) draw(f *frame.Frame, t float64) {
	for r := range tr.height {
		half, v := tr.shape(r)
		y := tr.top + r
		for dx := -half; dx <= half; dx++ {
			u := float64(dx) / math.Max(1, float64(half))
			f.Set(tr.cx+dx, y, needle(tr.cx+dx, y, dx, half, u, v))
			tr.decorate(f, t, tr.cx+dx, y, u, v, half)
		}
	}
}

// needle draws one cell of foliage: branches point outward and down, lower
// parts of each tier catch more light, and light comes from the upper left.
func needle(x, y, dx, half int, u, v float64) frame.Cell {
	shade := 0.25 + 0.45*v - 0.2*u + 0.2*(hash(x, y, 7)-0.5)
	bg := frame.Lerp(frame.Hex(0x03200f), frame.Hex(0x0d5a2a), shade)
	fg := frame.Lerp(frame.Hex(0x1d6e35), frame.Hex(0x8ef0a0), shade)
	var ch rune
	switch {
	case dx == -half:
		ch = '/'
	case dx == half:
		ch = '\\'
	case math.Abs(u) < 0.12:
		ch = pick("|^", hash(x, y, 8))
	case u < 0:
		ch = pick("/^*", hash(x, y, 8)*0.8)
	default:
		ch = pick("\\^*", hash(x, y, 8)*0.8)
	}
	if v > 0.8 && hash(x, y, 6) < 0.35 {
		ch, fg = pick("~-", hash(x, y, 5)), frame.Hex(0xe8f0ff)
	}
	return frame.Cell{Ch: ch, FG: fg, BG: bg}
}

func (tr xmasTree) decorate(f *frame.Frame, t float64, x, y int, u, v float64, half int) {
	if math.Abs(u) >= 0.98 {
		return
	}
	tierRows := float64(tr.height) / float64(tr.tiers)
	if math.Abs(v-swag(u)) < 0.6/math.Max(1, tierRows) {
		garland(f, t, x, y, u)
		return
	}
	if hash(x, y, 9) < 0.06 {
		ornament(f, t, x, y)
	}
}

// swag is where a garland hangs inside a tier: pinned near the tier's
// edges and sagging lowest in the middle.
func swag(u float64) float64 {
	return 0.3 + 0.45*(1-u*u)
}

// garland is a strand of bulbs draped across each tier; a wave of
// brightness chases along it.
func garland(f *frame.Frame, t float64, x, y int, u float64) {
	b := 0.45 + 0.55*pulse(u*9-t*5+float64(y)*0.7)
	if x%2 != 0 {
		f.Put(x, y, '~', frame.Lerp(frame.Hex(0x8a7428), frame.Hex(0xf0d27a), b))
		return
	}
	c := frame.HSV(float64(x*37+y*11)+t*40, 0.5, 1)
	f.Put(x, y, 'o', frame.Lerp(c.Scale(0.4), c, b))
	f.SetBG(x, y, f.At(x, y).BG.Add(c.Scale(0.3*b)))
}

func ornament(f *frame.Frame, t float64, x, y int) {
	c := ornamentColors[int(hash(x, y, 10)*float64(len(ornamentColors)))]
	b := pulse(t*3 + hash(x, y, 11)*math.Pi*2)
	f.Put(x, y, pick("oO@", hash(x, y, 12)), frame.Lerp(c.Scale(0.35), c, b))
	f.SetBG(x, y, f.At(x, y).BG.Add(c.Scale(0.25*b)))
}

func (tr xmasTree) trunk(f *frame.Frame, groundY int) {
	half := max(1, tr.height/16)
	for y := tr.top + tr.height; y <= groundY; y++ {
		for dx := -half; dx <= half; dx++ {
			shade := 0.6 - 0.3*float64(dx)/float64(half+1) + 0.2*hash(dx, y, 13)
			f.Set(tr.cx+dx, y, frame.Cell{
				Ch: pick("|#|", hash(dx, y, 14)),
				FG: frame.Lerp(frame.Hex(0x3a200c), frame.Hex(0xb07a45), shade),
				BG: frame.Lerp(frame.Hex(0x1f1006), frame.Hex(0x5a3518), shade),
			})
		}
	}
}

// star draws a glowing star whose rays twinkle; its size follows the tree.
func (tr xmasTree) star(f *frame.Frame, t float64) {
	cy, cx := tr.top-1, tr.cx
	size := max(2, tr.height/8)
	b := pulse(t * 2.5)
	gold := frame.Lerp(frame.Hex(0xffb000), frame.Hex(0xfff7c2), b)
	glow(f, float64(cx), float64(cy), float64(size)*5+3*b, frame.Hex(0x6b5200), 0.9)
	rays := []struct {
		dx, dy int
		ch     rune
		reach  float64
	}{
		{0, -1, '|', 1}, {0, 1, '|', 1}, {-1, 0, '-', 2}, {1, 0, '-', 2},
		{-1, -1, '\\', 0.7}, {1, 1, '\\', 0.7}, {1, -1, '/', 0.7}, {-1, 1, '/', 0.7},
	}
	for i, ray := range rays {
		length := float64(size) * ray.reach * (0.6 + 0.4*pulse(t*4+float64(i)*1.3))
		for k := 1; float64(k) <= length; k++ {
			fade := 1 - float64(k-1)/math.Max(1, length)
			f.Put(cx+ray.dx*k, cy+ray.dy*k, ray.ch, gold.Scale(0.5+0.5*fade))
		}
	}
	f.Put(cx-1, cy, '<', gold)
	f.Put(cx+1, cy, '>', gold)
	f.Put(cx, cy, '*', frame.Hex(0xffffff))
}

func (tr xmasTree) presents(f *frame.Frame, groundY int) {
	unit := max(1, tr.height/24)
	boxes := []struct {
		offset, w, h int
		c            frame.RGB
	}{
		{-6, 5, 2, frame.Hex(0xd7263d)}, {-3, 3, 1, frame.Hex(0x1b998b)},
		{3, 4, 2, frame.Hex(0x2e86de)}, {7, 3, 1, frame.Hex(0xf9c80e)},
	}
	for _, b := range boxes {
		w, h := b.w*unit, b.h*unit
		left := tr.cx + b.offset*unit
		if b.offset < 0 {
			left -= w
		}
		giftBox(f, left, groundY-h+1, w, h, b.c, unit > 1)
	}
}

func giftBox(f *frame.Frame, left, top, w, h int, c frame.RGB, bow bool) {
	ribbon := frame.Hex(0xfff2b3)
	for y := top; y < top+h; y++ {
		for x := left; x < left+w; x++ {
			ch, fg := pick(" .", hash(x, y, 15)), c.Scale(1.3)
			switch {
			case x == left+w/2:
				ch, fg = '|', ribbon
			case y == top+h/2:
				ch, fg = '=', ribbon
			}
			f.Set(x, y, frame.Cell{Ch: ch, FG: fg, BG: c.Scale(0.8 + 0.2*float64(y-top)/float64(h))})
		}
	}
	if !bow {
		return
	}
	f.Put(left+w/2-1, top-1, '>', ribbon)
	f.Put(left+w/2, top-1, '8', ribbon)
	f.Put(left+w/2+1, top-1, '<', ribbon)
}
