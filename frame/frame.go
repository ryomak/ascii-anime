package frame

// Cell is one character position: a glyph drawn in FG over BG.
type Cell struct {
	Ch rune
	FG RGB
	BG RGB
}

// Blank returns a space on the given background.
func Blank(bg RGB) Cell {
	return Cell{Ch: ' ', BG: bg}
}

// Frame is a W x H grid of cells. Writes outside the grid are ignored so that
// scenes can draw particles near the edges without bounds checks.
type Frame struct {
	W, H  int
	cells []Cell
}

// New returns a frame filled with fill. Negative sizes are treated as zero.
func New(w, h int, fill Cell) *Frame {
	w, h = max(w, 0), max(h, 0)
	cells := make([]Cell, w*h)
	for i := range cells {
		cells[i] = fill
	}
	return &Frame{W: w, H: h, cells: cells}
}

// In reports whether (x, y) lies inside the frame.
func (f *Frame) In(x, y int) bool {
	return x >= 0 && y >= 0 && x < f.W && y < f.H
}

// At returns the cell at (x, y), or a zero Cell when out of range.
func (f *Frame) At(x, y int) Cell {
	if !f.In(x, y) {
		return Cell{}
	}
	return f.cells[y*f.W+x]
}

// Set replaces the cell at (x, y).
func (f *Frame) Set(x, y int, c Cell) {
	if f.In(x, y) {
		f.cells[y*f.W+x] = c
	}
}

// Put draws a glyph at (x, y), keeping the existing background.
func (f *Frame) Put(x, y int, ch rune, fg RGB) {
	if f.In(x, y) {
		i := y*f.W + x
		f.cells[i].Ch, f.cells[i].FG = ch, fg
	}
}

// SetBG changes only the background at (x, y).
func (f *Frame) SetBG(x, y int, bg RGB) {
	if f.In(x, y) {
		f.cells[y*f.W+x].BG = bg
	}
}

// Text draws s starting at (x, y), keeping backgrounds. color picks the
// foreground for the i-th rune.
func (f *Frame) Text(x, y int, s string, color func(i int) RGB) {
	i := 0
	for _, r := range s {
		f.Put(x+i, y, r, color(i))
		i++
	}
}

// Clone returns an independent copy.
func (f *Frame) Clone() *Frame {
	cells := make([]Cell, len(f.cells))
	copy(cells, f.cells)
	return &Frame{W: f.W, H: f.H, cells: cells}
}

// Equal reports whether two frames have the same size and cells.
func (f *Frame) Equal(o *Frame) bool {
	if f.W != o.W || f.H != o.H {
		return false
	}
	for i := range f.cells {
		if f.cells[i] != o.cells[i] {
			return false
		}
	}
	return true
}
