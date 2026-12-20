package glyph

import "testing"

func TestMasks(t *testing.T) {
	if Mask(' ') != nil || Mask(0x2800) != nil {
		t.Error("blank cells should have no mask")
	}
	half := Mask(UpperHalfBlock)
	if half.Pix[0] != 255 || half.Pix[(H-1)*half.Stride] != 0 {
		t.Error("▀ should cover the top and leave the bottom empty")
	}
	if c := Coverage('⣿', 2, 4); c[0] == 0 || c[7] == 0 {
		t.Errorf("full braille should cover every dot cell, got %v", c)
	}
	if c := Coverage('|', 3, 1); c[1] <= c[0] || c[1] <= c[2] {
		t.Errorf("'|' should be ink in the middle column, got %v", c)
	}
}
