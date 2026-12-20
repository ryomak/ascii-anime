// Package render turns frames into terminal output, plain text or images.
package render

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/ryomak/ascii-anime/frame"
)

const (
	syncBegin = "\x1b[?2026h"
	syncEnd   = "\x1b[?2026l"
	reset     = "\x1b[0m"
)

// ANSI writes f as 24-bit color escape sequences, one line per row.
// Color codes are emitted only when they change.
func ANSI(w io.Writer, f *frame.Frame) error {
	bw := bufio.NewWriter(w)
	pen := newPen(bw)
	for y := range f.H {
		for x := range f.W {
			pen.cell(f.At(x, y))
		}
		pen.str(reset + "\n")
		pen.forget()
	}
	if pen.err != nil {
		return pen.err
	}
	return bw.Flush()
}

// Diff redraws only the cells of cur that differ from prev, positioning the
// cursor absolutely (origin at the top-left of the screen). A nil or
// differently sized prev triggers a full redraw.
func Diff(w io.Writer, prev, cur *frame.Frame) error {
	bw := bufio.NewWriter(w)
	pen := newPen(bw)
	pen.str(syncBegin)
	full := prev == nil || prev.W != cur.W || prev.H != cur.H
	for y := range cur.H {
		cursorX := -1
		for x := range cur.W {
			c := cur.At(x, y)
			if !full && prev.At(x, y) == c {
				continue
			}
			if cursorX != x {
				pen.str(fmt.Sprintf("\x1b[%d;%dH", y+1, x+1))
			}
			pen.cell(c)
			cursorX = x + 1
		}
	}
	pen.str(reset + syncEnd)
	if pen.err != nil {
		return pen.err
	}
	return bw.Flush()
}

// Plain returns the glyphs of f without color, rows separated by newlines.
func Plain(f *frame.Frame) string {
	var b strings.Builder
	for y := range f.H {
		for x := range f.W {
			b.WriteRune(f.At(x, y).Ch)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// pen tracks the current terminal colors to avoid redundant escapes.
type pen struct {
	w      *bufio.Writer
	fg, bg *frame.RGB
	err    error
}

func newPen(w *bufio.Writer) *pen { return &pen{w: w} }

func (p *pen) forget() { p.fg, p.bg = nil, nil }

func (p *pen) str(s string) {
	if p.err == nil {
		_, p.err = p.w.WriteString(s)
	}
}

func (p *pen) cell(c frame.Cell) {
	if p.bg == nil || *p.bg != c.BG {
		p.str(fmt.Sprintf("\x1b[48;2;%d;%d;%dm", c.BG.R, c.BG.G, c.BG.B))
		p.bg = &c.BG
	}
	if c.Ch != ' ' && (p.fg == nil || *p.fg != c.FG) {
		p.str(fmt.Sprintf("\x1b[38;2;%d;%d;%dm", c.FG.R, c.FG.G, c.FG.B))
		p.fg = &c.FG
	}
	ch := c.Ch
	if ch == 0 {
		ch = ' '
	}
	if p.err == nil {
		_, p.err = p.w.WriteRune(ch)
	}
}
