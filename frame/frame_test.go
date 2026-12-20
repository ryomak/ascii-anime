package frame

import "testing"

func TestSetOutsideIsIgnored(t *testing.T) {
	f := New(3, 2, Blank(RGB{}))
	f.Set(-1, 0, Cell{Ch: 'x'})
	f.Set(3, 1, Cell{Ch: 'x'})
	f.Put(0, 5, 'x', RGB{})
	if !f.Equal(New(3, 2, Blank(RGB{}))) {
		t.Fatal("out-of-range writes changed the frame")
	}
	if got := f.At(10, 10); got != (Cell{}) {
		t.Fatalf("At out of range = %+v, want zero cell", got)
	}
}

func TestPutKeepsBackground(t *testing.T) {
	bg := Hex(0x112233)
	f := New(2, 1, Blank(bg))
	f.Put(1, 0, '@', Hex(0xffffff))
	if got := f.At(1, 0); got != (Cell{Ch: '@', FG: Hex(0xffffff), BG: bg}) {
		t.Fatalf("got %+v", got)
	}
}

func TestCloneIsIndependent(t *testing.T) {
	f := New(1, 1, Blank(RGB{}))
	c := f.Clone()
	c.Put(0, 0, 'x', RGB{})
	if f.At(0, 0).Ch != ' ' {
		t.Fatal("mutating the clone changed the original")
	}
}

func TestColors(t *testing.T) {
	tests := []struct {
		name string
		got  RGB
		want RGB
	}{
		{"lerp mid", Lerp(Hex(0x000000), Hex(0xfefefe), 0.5), Hex(0x7f7f7f)},
		{"lerp clamps", Lerp(Hex(0x000000), Hex(0xffffff), 2), Hex(0xffffff)},
		{"add saturates", Hex(0xf0f0f0).Add(Hex(0x202020)), Hex(0xffffff)},
		{"hsv red", HSV(0, 1, 1), Hex(0xff0000)},
		{"hsv wraps", HSV(480, 1, 1), Hex(0x00ff00)},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s: got %+v, want %+v", tt.name, tt.got, tt.want)
		}
	}
}
