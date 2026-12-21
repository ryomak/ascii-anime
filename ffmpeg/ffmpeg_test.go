package ffmpeg

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func needFFmpeg(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe not installed")
	}
}

func hideFFmpeg(t *testing.T) {
	t.Helper()
	t.Setenv("PATH", t.TempDir())
}

func ffmpegRun(t *testing.T, args ...string) {
	t.Helper()
	args = append([]string{"-loglevel", "error", "-y"}, args...)
	if out, err := exec.CommandContext(t.Context(), "ffmpeg", args...).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg %v: %v: %s", args, err, out)
	}
}

// makeClip writes a 320x180 clip. rotation > 0 tags it like a phone video:
// the pixels stay landscape and only the display matrix says to rotate.
func makeClip(t *testing.T, rotation string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "clip.mp4")
	ffmpegRun(t, "-f", "lavfi", "-i", "testsrc=size=320x180:rate=5:duration=1", "-c:v", "libx264", "-pix_fmt", "yuv420p", path)
	if rotation == "" {
		return path
	}
	rotated := filepath.Join(dir, "rotated.mp4")
	ffmpegRun(t, "-display_rotation", rotation, "-i", path, "-c", "copy", rotated)
	return rotated
}

func TestProbeSwapsSizeForRotatedVideo(t *testing.T) {
	needFFmpeg(t)
	tests := []struct {
		rotation string
		w, h     int
	}{
		{"", 320, 180},
		{"90", 180, 320},
		{"-90", 180, 320},
		{"180", 320, 180},
	}
	for _, tt := range tests {
		info, err := Probe(t.Context(), makeClip(t, tt.rotation))
		if err != nil {
			t.Fatal(err)
		}
		if info.Width != tt.w || info.Height != tt.h || info.FPS != 5 || info.Duration != 1 {
			t.Errorf("rotation %q: got %+v, want %dx%d@5", tt.rotation, info, tt.w, tt.h)
		}
	}
}

func TestDecodeRejectsEmptySize(t *testing.T) {
	n := 0
	for _, err := range Decode(t.Context(), "clip.mp4", DecodeOptions{}) {
		if err == nil {
			t.Fatal("decoded a frame with zero size")
		}
		if n++; n > 1 {
			t.Fatal("stream continued after error")
		}
	}
}

func TestDecodeReportsFFmpegError(t *testing.T) {
	needFFmpeg(t)
	var got error
	for _, err := range Decode(t.Context(), filepath.Join(t.TempDir(), "missing.mp4"), DecodeOptions{Width: 4, Height: 4}) {
		got = err
	}
	if got == nil {
		t.Fatal("expected an error for a missing file")
	}
}

func TestMissingFFmpegReportsClearError(t *testing.T) {
	hideFFmpeg(t)
	_, err := Probe(t.Context(), "clip.mp4")
	if err == nil || !errors.Is(err, ErrNotFound) {
		t.Fatalf("Probe err = %v, want ErrNotFound", err)
	}
	if !strings.Contains(err.Error(), "ffprobe") {
		t.Errorf("Probe error should name ffprobe: %v", err)
	}

	var got error
	for _, err := range Decode(t.Context(), "clip.mp4", DecodeOptions{Width: 4, Height: 4}) {
		got = err
	}
	if got == nil || !errors.Is(got, ErrNotFound) {
		t.Fatalf("Decode err = %v, want ErrNotFound", got)
	}

	_, err = NewEncoder(t.Context(), filepath.Join(t.TempDir(), "out.mp4"), EncodeOptions{Width: 2, Height: 2, FPS: 10})
	if err == nil || !errors.Is(err, ErrNotFound) {
		t.Fatalf("NewEncoder err = %v, want ErrNotFound", err)
	}
}

func TestParseRate(t *testing.T) {
	for in, want := range map[string]float64{"30000/1001": 30000.0 / 1001, "25/1": 25, "24": 24, "0/0": 0, "x": 0} {
		if got := parseRate(in); got != want {
			t.Errorf("parseRate(%q) = %g, want %g", in, got, want)
		}
	}
}
