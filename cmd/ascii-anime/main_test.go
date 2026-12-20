package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestList(t *testing.T) {
	var out bytes.Buffer
	if err := run(t.Context(), []string{"list"}, &out, &out); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"christmas", "aurora", "fireflies", "moonsea", "warp"} {
		if !strings.Contains(out.String(), name) {
			t.Errorf("list is missing %s", name)
		}
	}
}

func TestRejectsBadInput(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{[]string{"dance"}, "unknown command"},
		{[]string{"render", "christmas"}, "-o is required"},
		{[]string{"render", "nope", "-o", "x.mp4"}, "ascii-anime list"},
		{[]string{"render", "warp", "-o", "x.mp4", "-fps", "0"}, "-fps must be between"},
		{[]string{"render", "warp", "-o", "x.mp4", "-d", "0"}, "-d must be greater than 0"},
		{[]string{"play"}, "exactly one argument"},
		{[]string{"convert", "missing.mp4"}, "input:"},
	}
	for _, tt := range tests {
		var out bytes.Buffer
		err := run(t.Context(), tt.args, &out, &out)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%v: err = %v, want %q", tt.args, err, tt.want)
		}
	}
}

func TestRenderTextWithFlagsAfterArg(t *testing.T) {
	out := filepath.Join(t.TempDir(), "warp.txt")
	var stderr bytes.Buffer
	err := run(t.Context(), []string{"render", "warp", "-o", out, "-w", "10", "-h", "3", "-fps", "5", "-d", "1s"}, &stderr, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(data), "\f"); n != 4 {
		t.Errorf("got %d frame breaks, want 4 (5 frames)", n)
	}
}
