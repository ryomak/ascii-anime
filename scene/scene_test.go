package scene

import (
	"errors"
	"testing"
)

func TestBuiltinsAreDeterministicAndAnimated(t *testing.T) {
	for _, s := range All() {
		t.Run(s.Name(), func(t *testing.T) {
			a, b := s.Render(1.5, 80, 24), s.Render(1.5, 80, 24)
			if !a.Equal(b) {
				t.Error("same t produced different frames")
			}
			if a.Equal(s.Render(2.0, 80, 24)) {
				t.Error("frame did not change over time")
			}
			if a.W != 80 || a.H != 24 {
				t.Errorf("size = %dx%d, want 80x24", a.W, a.H)
			}
		})
	}
}

func TestBuiltinsSurviveTinyAndHugeSizes(t *testing.T) {
	sizes := [][2]int{{0, 0}, {1, 1}, {3, 2}, {10, 4}, {400, 120}}
	for _, s := range All() {
		for _, sz := range sizes {
			f := s.Render(3.7, sz[0], sz[1])
			if f.W != sz[0] || f.H != sz[1] {
				t.Errorf("%s %v: size = %dx%d", s.Name(), sz, f.W, f.H)
			}
		}
	}
}

func TestBuiltinsDrawOnlyASCII(t *testing.T) {
	for _, s := range All() {
		f := s.Render(2, 120, 40)
		for y := range f.H {
			for x := range f.W {
				if ch := f.At(x, y).Ch; ch < 0x20 || ch > 0x7e {
					t.Fatalf("%s: non-ASCII glyph %q at %d,%d", s.Name(), ch, x, y)
				}
			}
		}
	}
}

func TestGet(t *testing.T) {
	if s, err := Get("christmas"); err != nil || s.Name() != "christmas" {
		t.Fatalf("Get(christmas) = %v, %v", s, err)
	}
	if _, err := Get("nope"); !errors.Is(err, ErrUnknown) {
		t.Fatalf("Get(nope) err = %v, want ErrUnknown", err)
	}
}

func BenchmarkRender(b *testing.B) {
	for _, s := range All() {
		b.Run(s.Name(), func(b *testing.B) {
			t := 0.0
			for b.Loop() {
				s.Render(t, 160, 48)
				t += 0.05
			}
		})
	}
}
