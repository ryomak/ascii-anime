package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
	"time"
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func plain(s string) string { return ansi.ReplaceAllString(s, "") }

func TestFormatProgress(t *testing.T) {
	tests := []struct {
		name  string
		state progressState
		want  []string
		not   []string
	}{
		{
			"midway shows percent, counts, elapsed, eta and rate",
			progressState{label: "converting a.mp4", done: 250, total: 1000, elapsed: 10 * time.Second},
			[]string{"converting a.mp4", " 25%", "250/1000 frames", "0:10", "ETA 0:30", "25.0 fps"},
			nil,
		},
		{
			"overshoot is clamped to 100%",
			progressState{label: "x", done: 1003, total: 1000, elapsed: time.Minute},
			[]string{"100%", "1000/1000 frames", "1:00"},
			[]string{"ETA"},
		},
		{
			"unknown total sweeps without percent",
			progressState{label: "x", done: 42, elapsed: 2 * time.Second},
			[]string{"42 frames", "21.0 fps"},
			[]string{"%", "ETA"},
		},
		{
			"finished mark replaces the spinner",
			progressState{label: "x", done: 10, total: 10, elapsed: time.Hour + 2*time.Second, mark: "✓"},
			[]string{"✓ x", "100%", "1:00:02"},
			nil,
		},
	}
	for _, tt := range tests {
		got := plain(formatProgress(tt.state))
		for _, w := range tt.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: %q missing %q", tt.name, got, w)
			}
		}
		for _, n := range tt.not {
			if strings.Contains(got, n) {
				t.Errorf("%s: %q should not contain %q", tt.name, got, n)
			}
		}
	}
}

func TestBarFillsWithProgress(t *testing.T) {
	count := func(ratio float64) int { return strings.Count(plain(fillBar(ratio, 0)), string(fullBarGlyph)) }
	if count(0) != 0 || count(0.5) != barWidth/2 || count(1) != barWidth {
		t.Errorf("filled cells: 0%%=%d 50%%=%d 100%%=%d", count(0), count(0.5), count(1))
	}
	if a, b := plain(sweepBar(0)), plain(sweepBar(5)); a == b {
		t.Error("indeterminate bar should move between ticks")
	}
}

func TestProgressIsSilentWhenNotATerminal(t *testing.T) {
	var buf bytes.Buffer
	bar := startProgress(&buf, "x")
	bar.Update(1, 2)
	bar.Finish(nil)
	if buf.Len() != 0 {
		t.Errorf("wrote %q to a non-terminal", buf.String())
	}
}
