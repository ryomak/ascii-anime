package display

import (
	"errors"
	"testing"

	"github.com/ryomak/ascii-anime/frame"
)

func TestGridBuildsCells(t *testing.T) {
	rows := []string{"Ab", "c "}
	colors := [][]frame.RGB{
		{frame.Hex(0xff0000), frame.Hex(0x00ff00)},
		{frame.Hex(0x0000ff), frame.Hex(0xffffff)},
	}
	f, err := Grid(rows, colors)
	if err != nil {
		t.Fatal(err)
	}
	if f.W != 2 || f.H != 2 {
		t.Fatalf("size %dx%d", f.W, f.H)
	}
	if got := f.At(0, 0); got != (frame.Cell{Ch: 'A', FG: frame.Hex(0xff0000)}) {
		t.Fatalf("cell 0,0 = %+v", got)
	}
	if got := f.At(1, 0); got.Ch != 'b' || got.FG != frame.Hex(0x00ff00) {
		t.Fatalf("cell 1,0 = %+v", got)
	}
	if got := f.At(0, 1); got.Ch != 'c' || got.FG != frame.Hex(0x0000ff) {
		t.Fatalf("cell 0,1 = %+v", got)
	}
	if got := f.At(1, 1); got.Ch != ' ' {
		t.Fatalf("space cell = %+v", got)
	}
}

func TestGridNilColorsAreWhite(t *testing.T) {
	f, err := Grid([]string{"Z"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := f.At(0, 0)
	if got.Ch != 'Z' || got.FG != (frame.RGB{R: 255, G: 255, B: 255}) || got.BG != (frame.RGB{}) {
		t.Fatalf("got %+v", got)
	}
}

func TestGridRejectsShapeMismatch(t *testing.T) {
	if _, err := Grid(nil, nil); err == nil {
		t.Fatal("empty grid: want error")
	}
	if _, err := Grid([]string{"ab", "c"}, nil); err == nil {
		t.Fatal("ragged rows: want error")
	}
	if _, err := Grid([]string{"ab"}, [][]frame.RGB{{frame.Hex(0xff0000)}}); err == nil {
		t.Fatal("short color row: want error")
	}
}

func TestShowUnsupportedOffBrowser(t *testing.T) {
	f := frame.New(1, 1, frame.Blank(frame.RGB{}))
	if err := Show(f); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Show off browser: got %v, want %v", err, ErrUnsupported)
	}
	if err := ShowGrid([]string{"A"}, nil); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("ShowGrid off browser: got %v, want %v", err, ErrUnsupported)
	}
}
