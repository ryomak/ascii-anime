package main

import (
	"bytes"
	"image"
	"image/png"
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
	t.Setenv("PATH", t.TempDir())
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

func TestConvertStillWithoutFFmpeg(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	src := filepath.Join(dir, "white.png")
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	file, err := os.Create(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}
	file.Close()

	var stdout, stderr bytes.Buffer
	if err := run(t.Context(), []string{"convert", src, "-cols", "20", "-mono"}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "@@@@") {
		t.Fatalf("still convert output looks wrong: %q", stdout.String())
	}
}

func TestConvertVideoWithoutFFmpeg(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	src := filepath.Join(t.TempDir(), "clip.mp4")
	if err := os.WriteFile(src, []byte("not really a video"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	err := run(t.Context(), []string{"convert", src}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "ffmpeg is not installed") {
		t.Fatalf("err = %v, want a missing-ffmpeg error", err)
	}
}
