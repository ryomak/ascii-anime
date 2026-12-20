// Package frame defines the character grid that every scene, converter and
// renderer in ascii-anime exchanges.
package frame

import "math"

// RGB is a 24-bit color.
type RGB struct {
	R, G, B uint8
}

// Hex builds a color from 0xRRGGBB.
func Hex(v uint32) RGB {
	return RGB{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v)}
}

// Lerp blends a toward b by t (0 = a, 1 = b). t is clamped to [0, 1].
func Lerp(a, b RGB, t float64) RGB {
	t = clamp01(t)
	mix := func(x, y uint8) uint8 {
		return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t))
	}
	return RGB{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B)}
}

// Scale multiplies every channel by k, saturating at 255.
func (c RGB) Scale(k float64) RGB {
	return RGB{R: sat(float64(c.R) * k), G: sat(float64(c.G) * k), B: sat(float64(c.B) * k)}
}

// Add sums two colors channel by channel, saturating at 255.
func (c RGB) Add(o RGB) RGB {
	return RGB{
		R: sat(float64(c.R) + float64(o.R)),
		G: sat(float64(c.G) + float64(o.G)),
		B: sat(float64(c.B) + float64(o.B)),
	}
}

// Luma returns perceived brightness in [0, 1].
func (c RGB) Luma() float64 {
	return (0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)) / 255
}

// HSV builds a color from hue (degrees, any range), saturation and value in [0, 1].
func HSV(h, s, v float64) RGB {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	s, v = clamp01(s), clamp01(v)
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return RGB{R: sat((r + m) * 255), G: sat((g + m) * 255), B: sat((b + m) * 255)}
}

func sat(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}

func clamp01(t float64) float64 {
	return math.Max(0, math.Min(1, t))
}
