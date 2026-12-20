package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/term"

	"github.com/ryomak/ascii-anime/frame"
)

var spinner = []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")

const (
	barWidth      = 28
	redrawEvery   = 80 * time.Millisecond
	clearLine     = "\r\x1b[2K"
	resetColor    = "\x1b[0m"
	dimColor      = "\x1b[38;2;90;90;110m"
	emptyBarGlyph = '░'
	fullBarGlyph  = '█'
)

// progressState is one snapshot of an export, rendered by formatProgress.
type progressState struct {
	label       string
	done, total int
	elapsed     time.Duration
	tick        int
	// mark replaces the spinner once the export has ended.
	mark string
}

// formatProgress draws a spinner, a rainbow bar, the percentage, frame
// counts, elapsed time, the remaining-time estimate and throughput. With an
// unknown total the bar shows a block sweeping back and forth instead.
func formatProgress(s progressState) string {
	var b strings.Builder
	mark := s.mark
	if mark == "" {
		mark = "\x1b[38;2;255;210;90m" + string(spinner[s.tick%len(spinner)])
	}
	fmt.Fprintf(&b, "%s%s %s ", mark, resetColor, s.label)
	rate := 0.0
	if s.elapsed > 0 {
		rate = float64(s.done) / s.elapsed.Seconds()
	}
	if s.total <= 0 {
		b.WriteString(sweepBar(s.tick))
		fmt.Fprintf(&b, " %d frames  %s", s.done, clock(s.elapsed))
	} else {
		ratio := math.Min(1, float64(s.done)/float64(s.total))
		b.WriteString(fillBar(ratio, s.tick))
		fmt.Fprintf(&b, " %3d%%  %d/%d frames  %s", int(ratio*100), min(s.done, s.total), s.total, clock(s.elapsed))
		if rate > 0 && s.done < s.total {
			fmt.Fprintf(&b, "  ETA %s", clock(time.Duration(float64(s.total-s.done)/rate*float64(time.Second))))
		}
	}
	if rate > 0 {
		fmt.Fprintf(&b, "  %s%.1f fps%s", dimColor, rate, resetColor)
	}
	return b.String()
}

// fillBar colors filled cells along a moving rainbow so the bar shimmers
// while it grows.
func fillBar(ratio float64, tick int) string {
	var b strings.Builder
	filled := int(math.Round(ratio * barWidth))
	for i := range barWidth {
		if i < filled {
			c := frame.HSV(float64(i*9-tick*12), 0.6, 1)
			fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm%c", c.R, c.G, c.B, fullBarGlyph)
			continue
		}
		fmt.Fprintf(&b, "%s%c", dimColor, emptyBarGlyph)
	}
	return b.String() + resetColor
}

func sweepBar(tick int) string {
	const block = 6
	span := barWidth - block
	pos := tick % (2 * span)
	if pos > span {
		pos = 2*span - pos
	}
	ratioStart, ratioEnd := pos, pos+block
	var b strings.Builder
	for i := range barWidth {
		if i >= ratioStart && i < ratioEnd {
			c := frame.HSV(float64(i*12-tick*10), 0.6, 1)
			fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm%c", c.R, c.G, c.B, fullBarGlyph)
			continue
		}
		fmt.Fprintf(&b, "%s%c", dimColor, emptyBarGlyph)
	}
	return b.String() + resetColor
}

func clock(d time.Duration) string {
	s := int(d.Round(time.Second).Seconds())
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// progressBar animates formatProgress on a terminal. It redraws on its own
// ticker, so the spinner keeps turning even while a single frame is slow
// (for example while ffmpeg starts up).
type progressBar struct {
	w           io.Writer
	label       string
	start       time.Time
	done, total atomic.Int64
	stop        chan struct{}
	wg          sync.WaitGroup
}

// startProgress begins animating when w is a terminal; otherwise it returns
// nil, and the nil bar's methods do nothing.
func startProgress(w io.Writer, label string) *progressBar {
	f, ok := w.(*os.File)
	if !ok || !term.IsTerminal(int(f.Fd())) {
		return nil
	}
	p := &progressBar{w: w, label: label, start: time.Now(), stop: make(chan struct{})}
	p.wg.Go(p.loop)
	return p
}

func (p *progressBar) loop() {
	t := time.NewTicker(redrawEvery)
	defer t.Stop()
	for tick := 0; ; tick++ {
		p.draw(tick, "")
		select {
		case <-p.stop:
			return
		case <-t.C:
		}
	}
}

func (p *progressBar) draw(tick int, mark string) {
	fmt.Fprint(p.w, clearLine+formatProgress(progressState{
		label: p.label, done: int(p.done.Load()), total: int(p.total.Load()),
		elapsed: time.Since(p.start), tick: tick, mark: mark,
	}))
}

// Update records progress; it is safe to call from the export goroutine.
func (p *progressBar) Update(done, total int) {
	if p == nil {
		return
	}
	p.done.Store(int64(done))
	p.total.Store(int64(total))
}

// Finish stops the animation and leaves the final state on its own line:
// a check mark with a full bar on success, a cross where it stopped on error.
func (p *progressBar) Finish(err error) {
	if p == nil {
		return
	}
	close(p.stop)
	p.wg.Wait()
	mark := "\x1b[38;2;255;90;90m✗"
	if err == nil {
		mark = "\x1b[38;2;110;230;140m✓"
		if total := p.total.Load(); total > 0 {
			p.done.Store(total)
		}
	}
	p.draw(0, mark)
	fmt.Fprintln(p.w)
}
