package convert

import (
	"image"
	"math"
	"sync"

	"github.com/ryomak/ascii-anime/frame"
	"github.com/ryomak/ascii-anime/glyph"
)

// shapeCols x shapeRows is the sub-pixel grid sampled per cell in ModeShape.
// Its 1:2 aspect matches a character cell, so source pixels stay square.
const (
	shapeCols = 4
	shapeRows = 8
	shapeN    = shapeCols * shapeRows
)

// shapeGlyph is a candidate character prepared for least-squares matching:
// its coverage with the mean removed, and the variance of that coverage.
type shapeGlyph struct {
	ch       rune
	coverage [shapeN]float64
	centered [shapeN]float64
	variance float64
}

var shapeTable = sync.OnceValue(func() []shapeGlyph {
	var table []shapeGlyph
	for ch := rune(0x21); ch <= 0x7e; ch++ {
		var g shapeGlyph
		g.ch = ch
		copy(g.coverage[:], glyph.Coverage(ch, shapeCols, shapeRows))
		mean := sum(g.coverage[:]) / shapeN
		for i, v := range g.coverage {
			g.centered[i] = v - mean
			g.variance += g.centered[i] * g.centered[i]
		}
		if g.variance > 1e-6 {
			table = append(table, g)
		}
	}
	return table
})

// flatVariance is the luma variance below which a cell is drawn as a plain
// background instead of a glyph.
const flatVariance = 0.004

// shapeCell fits each glyph as "background + ink * coverage" to the cell's
// luma and keeps the one with the smallest error, then colors the ink and
// the background with the source colors under and around the glyph.
func shapeCell(img image.Image, x, y int, opts Options) frame.Cell {
	var colors [shapeN]frame.RGB
	var luma [shapeN]float64
	for i := range shapeN {
		c := at(img, x*shapeCols+i%shapeCols, y*shapeRows+i/shapeCols)
		if opts.Invert {
			c = frame.RGB{R: 255 - c.R, G: 255 - c.G, B: 255 - c.B}
		}
		colors[i], luma[i] = c, c.Luma()
	}
	mean := sum(luma[:]) / shapeN
	variance := 0.0
	for _, l := range luma {
		variance += (l - mean) * (l - mean)
	}
	if variance/shapeN < flatVariance {
		c := tint(average(colors[:], nil, false), opts)
		return frame.Cell{Ch: pick(flatRamp, mean), FG: lift(c), BG: c.Scale(shapeBGDim)}
	}
	best, bestScore := shapeTable()[0], -1.0
	for _, g := range shapeTable() {
		cov := 0.0
		for i, l := range luma {
			cov += (l - mean) * g.centered[i]
		}
		if score := cov * cov / g.variance; score > bestScore {
			best, bestScore = g, score
		}
	}
	return frame.Cell{
		Ch: best.ch,
		FG: lift(tint(average(colors[:], best.coverage[:], false), opts)),
		BG: tint(average(colors[:], best.coverage[:], true), opts).Scale(shapeBGDim),
	}
}

// shapeBGDim darkens backgrounds and lift brightens ink so the characters
// stand out from the colors behind them instead of melting into a mosaic.
const shapeBGDim = 0.5

// flatRamp textures cells with no edges by brightness, so smooth areas read
// as ASCII too rather than as plain colored blocks.
const flatRamp = " .:-=+*#%@"

func lift(c frame.RGB) frame.RGB {
	return c.Scale(1.25).Add(frame.RGB{R: 24, G: 24, B: 24})
}

func pick(ramp string, v float64) rune {
	rs := []rune(ramp)
	return rs[min(len(rs)-1, int(math.Max(0, v)*float64(len(rs))))]
}

// average weights colors by coverage (or by 1-coverage when inverse is set);
// nil weights give the plain mean.
func average(colors []frame.RGB, weights []float64, inverse bool) frame.RGB {
	var r, g, b, total float64
	for i, c := range colors {
		w := 1.0
		if weights != nil {
			w = weights[i]
			if inverse {
				w = 1 - w
			}
		}
		r, g, b, total = r+w*float64(c.R), g+w*float64(c.G), b+w*float64(c.B), total+w
	}
	if total == 0 {
		return frame.RGB{}
	}
	return frame.RGB{R: uint8(math.Round(r / total)), G: uint8(math.Round(g / total)), B: uint8(math.Round(b / total))}
}

func tint(c frame.RGB, opts Options) frame.RGB {
	if opts.Color {
		return c
	}
	l := uint8(c.Luma() * 255)
	return frame.RGB{R: l, G: l, B: l}
}

func sum(vs []float64) float64 {
	s := 0.0
	for _, v := range vs {
		s += v
	}
	return s
}
