package anim

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ryomak/ascii-anime/frame"
)

func endless() Source {
	return func(yield func(*frame.Frame, error) bool) {
		for {
			if !yield(frame.New(2, 1, frame.Blank(frame.RGB{})), nil) {
				return
			}
		}
	}
}

func TestExportCanceledReportsErrorAndRemovesFile(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	path := filepath.Join(t.TempDir(), "out.txt")
	err := Export(ctx, path, endless(), ExportOptions{FPS: 10, Progress: func(n int) {
		if n == 3 {
			cancel()
		}
	}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if _, statErr := os.Stat(path); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("partial file left behind: %v", statErr)
	}
}

func TestPlayStopsCleanlyOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var buf bytes.Buffer
	if err := Play(ctx, &buf, endless(), 60); err != nil {
		t.Fatalf("Ctrl-C should end playback without error, got %v", err)
	}
	if !bytes.HasSuffix(buf.Bytes(), []byte(altScreenOff)) {
		t.Error("terminal was not restored")
	}
}

func TestRejectsNonPositiveFPS(t *testing.T) {
	var buf bytes.Buffer
	if err := Play(t.Context(), &buf, endless(), -1); err == nil {
		t.Error("Play accepted fps -1")
	}
	if err := Export(t.Context(), filepath.Join(t.TempDir(), "x.txt"), endless(), ExportOptions{}); err == nil {
		t.Error("Export accepted fps 0")
	}
	for _, err := range FromScene(nil, SceneOptions{Width: 1, Height: 1}) {
		if err == nil {
			t.Error("FromScene accepted fps 0")
		}
		break
	}
}

func TestExportRejectsHugeVideo(t *testing.T) {
	huge := func(yield func(*frame.Frame, error) bool) {
		yield(frame.New(1000, 500, frame.Blank(frame.RGB{})), nil)
	}
	err := Export(t.Context(), filepath.Join(t.TempDir(), "x.mp4"), huge, ExportOptions{FPS: 10, Scale: 8})
	if err == nil {
		t.Fatal("expected a size error before allocating a 56000px frame")
	}
}
