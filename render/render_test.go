package render

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ryomak/ascii-anime/frame"
)

func sample() *frame.Frame {
	f := frame.New(3, 2, frame.Blank(frame.Hex(0x000010)))
	f.Put(0, 0, 'A', frame.Hex(0xff0000))
	f.Put(2, 1, 'B', frame.Hex(0x00ff00))
	return f
}

func TestPlain(t *testing.T) {
	if got, want := Plain(sample()), "A  \n  B\n"; got != want {
		t.Fatalf("Plain = %q, want %q", got, want)
	}
}

func TestANSIUsesTrueColor(t *testing.T) {
	var buf bytes.Buffer
	if err := ANSI(&buf, sample()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"\x1b[38;2;255;0;0mA", "\x1b[48;2;0;0;16m", "\x1b[38;2;0;255;0mB"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
	if n := strings.Count(out, "\n"); n != 2 {
		t.Errorf("got %d lines, want 2", n)
	}
}

func TestDiffRedrawsOnlyChangedCells(t *testing.T) {
	prev := sample()
	cur := prev.Clone()
	cur.Put(1, 0, 'Z', frame.Hex(0xffffff))

	var buf bytes.Buffer
	if err := Diff(&buf, prev, cur); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "\x1b[1;2H") || !strings.Contains(out, "Z") {
		t.Errorf("diff should move to row 1 col 2 and draw Z: %q", out)
	}
	if strings.ContainsAny(out, "AB") {
		t.Errorf("diff redrew unchanged cells: %q", out)
	}

	buf.Reset()
	if err := Diff(&buf, nil, cur); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "A") || !strings.Contains(buf.String(), "B") {
		t.Error("diff without prev should draw everything")
	}
}

func TestRasterPaintsCells(t *testing.T) {
	r := NewRaster(2)
	img := r.Image(sample())
	if b := img.Bounds(); b.Dx() != 3*CellW*2 || b.Dy() != 2*CellH*2 {
		t.Fatalf("size = %v", b)
	}
	// An empty cell is pure background.
	if c := img.RGBAAt(1*CellW*2+3, 3); c.R != 0 || c.B != 0x10 {
		t.Errorf("background pixel = %v", c)
	}
	// The glyph 'A' leaves red pixels inside its cell.
	red := false
	for y := range CellH * 2 {
		for x := range CellW * 2 {
			if c := img.RGBAAt(x, y); c.R > 200 && c.G < 50 {
				red = true
			}
		}
	}
	if !red {
		t.Error("glyph A was not drawn in red")
	}
}
