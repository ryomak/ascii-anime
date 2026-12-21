package convert

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestStillDecodeWithoutFFmpeg(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	path := filepath.Join(t.TempDir(), "white.png")
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for y := range 20 {
		for x := range 40 {
			img.Set(x, y, color.White)
		}
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}
	file.Close()

	w, h, err := StillSize(path)
	if err != nil {
		t.Fatal(err)
	}
	if w != 40 || h != 20 {
		t.Fatalf("StillSize = %dx%d, want 40x20", w, h)
	}

	n := 0
	for f, err := range Video(t.Context(), path, VideoOptions{Options: DefaultOptions(), Cols: 20, Rows: 5}) {
		if err != nil {
			t.Fatal(err)
		}
		if f.W != 20 || f.H != 5 {
			t.Fatalf("frame %dx%d, want 20x5", f.W, f.H)
		}
		n++
	}
	if n != 1 {
		t.Fatalf("got %d frames, want 1", n)
	}
}

func TestIsStill(t *testing.T) {
	if !IsStill("Photo.JPG") || IsStill("clip.mp4") || IsStill("anim.gif") {
		t.Fatal("IsStill classified the wrong extensions")
	}
}
