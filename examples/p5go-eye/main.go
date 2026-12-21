// Eye sketch for p5go WASM: a realistic eye fills the canvas and looks toward
// the cursor. Each frame is captured and redrawn as ASCII with ascii-anime.
//
//	GOOS=js GOARCH=wasm go build -o main.wasm .
package main

import (
	"fmt"
	"math"

	asciianime "github.com/ryomak/ascii-anime"
	"github.com/ryomak/ascii-anime/capture"
	"github.com/ryomak/ascii-anime/frame"
	"github.com/ryomak/p5go"
)

const cols = 96

var (
	lookX, lookY float64
	lastErr      string
)

func main() {
	err := p5go.Run("#app",
		p5go.Setup(setup),
		p5go.Draw(draw),
	)
	if err != nil {
		fmt.Println(err)
	}
	select {}
}

func setup(c *p5go.Canvas) {
	w := int(c.WindowWidth())
	h := int(c.WindowHeight())
	if w < 320 {
		w = 320
	}
	if h < 240 {
		h = 240
	}
	c.CreateCanvas(w, h)
	c.NoStroke()
	lookX, lookY = float64(w)/2, float64(h)/2
}

func draw(c *p5go.Canvas) {
	drawEye(c)

	img, err := capture.Query("canvas")
	if err != nil {
		lastErr = err.Error()
		return
	}
	f, err := asciianime.ConvertImage(img, cols)
	if err != nil {
		lastErr = err.Error()
		return
	}
	lastErr = ""
	drawASCII(c, f)
}

func drawEye(c *p5go.Canvas) {
	w, h := c.Width(), c.Height()
	cx, cy := w/2, h/2
	c.Background(28, 16, 14)

	// Ease the gaze toward the cursor, then keep the pupil inside the iris.
	lookX += (c.MouseX() - lookX) * 0.18
	lookY += (c.MouseY() - lookY) * 0.18
	span := math.Min(w, h)
	maxShift := span * 0.07
	dx, dy := lookX-cx, lookY-cy
	if dist := math.Hypot(dx, dy); dist > maxShift && dist > 0 {
		dx *= maxShift / dist
		dy *= maxShift / dist
	}
	ix, iy := cx+dx, cy+dy

	// Sclera fills the canvas. The iris stays large so ASCII conversion still reads as an eye.
	c.Fill(232, 224, 210)
	c.Ellipse(cx, cy, w*1.35, h*1.45)

	irisR := span * 0.42
	drawIris(c, ix, iy, irisR)

	pupilR := irisR * 0.38
	c.Fill(8, 8, 10)
	c.Ellipse(ix, iy, pupilR*2, pupilR*2)

	// Specular highlight stays toward the upper left of the pupil.
	c.Fill(255, 255, 255, 210)
	c.Ellipse(ix-pupilR*0.35, iy-pupilR*0.4, pupilR*0.45, pupilR*0.32)

	drawLid(c, cx, cy, w, h)
}

func drawIris(c *p5go.Canvas, x, y, r float64) {
	c.Fill(28, 62, 54)
	c.Ellipse(x, y, r*2.15, r*2.15)
	rings := []struct {
		scale   float64
		r, g, b float64
	}{
		{1.00, 36, 92, 78},
		{0.82, 52, 118, 92},
		{0.64, 74, 132, 88},
		{0.46, 42, 78, 64},
	}
	for _, ring := range rings {
		c.Fill(ring.r, ring.g, ring.b)
		c.Ellipse(x, y, r*2*ring.scale, r*2*ring.scale)
	}
	// Radial fibers.
	c.Stroke(18, 40, 34, 90)
	c.StrokeWeight(1)
	for i := 0; i < 48; i++ {
		a := float64(i) * math.Pi / 24
		c.Line(x+math.Cos(a)*r*0.42, y+math.Sin(a)*r*0.42, x+math.Cos(a)*r*0.98, y+math.Sin(a)*r*0.98)
	}
	c.NoStroke()
	// Limbus.
	c.NoFill()
	c.Stroke(16, 28, 24)
	c.StrokeWeight(r * 0.06)
	c.Ellipse(x, y, r*2.05, r*2.05)
	c.NoStroke()
}

func drawLid(c *p5go.Canvas, cx, cy, w, h float64) {
	c.Fill(46, 28, 24)
	// Thin lids at the top and bottom keep the eye readable without covering the iris.
	c.Ellipse(cx, -h*0.22, w*1.5, h*0.55)
	c.Ellipse(cx, h*1.22, w*1.5, h*0.55)
}

func drawASCII(c *p5go.Canvas, f *frame.Frame) {
	w, h := c.Width(), c.Height()
	cw := w / float64(f.W)
	ch := h / float64(f.H)
	c.Background(0)
	c.TextFont("monospace", ch*0.92)
	// p5go.TextAlign passes a single p5 align, so glyphs are placed on the baseline.
	c.TextAlign(p5go.CENTER)
	c.NoStroke()
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			cell := f.At(x, y)
			px := (float64(x) + 0.5) * cw
			py := float64(y)*ch + ch*0.78
			c.Fill(float64(cell.BG.R), float64(cell.BG.G), float64(cell.BG.B))
			c.Rect(float64(x)*cw, float64(y)*ch, cw+0.5, ch+0.5)
			if cell.Ch == 0 || cell.Ch == ' ' {
				continue
			}
			c.Fill(float64(cell.FG.R), float64(cell.FG.G), float64(cell.FG.B))
			c.Text(string(cell.Ch), px, py)
		}
	}
	if lastErr != "" {
		c.Fill(255, 80, 80)
		c.Text(lastErr, w/2, 16)
	}
}
