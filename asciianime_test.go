package asciianime_test

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	asciianime "github.com/ryomak/ascii-anime"
	"github.com/ryomak/ascii-anime/ffmpeg"
	"github.com/ryomak/ascii-anime/frame"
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

func writeWhitePNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRenderCustomSceneToText(t *testing.T) {
	blink := asciianime.SceneFunc{ID: "blink", Fn: func(tt float64, w, h int) *frame.Frame {
		f := frame.New(w, h, frame.Blank(frame.RGB{}))
		if int(tt*2)%2 == 0 {
			f.Put(0, 0, '*', frame.Hex(0xffffff))
		}
		return f
	}}
	out := filepath.Join(t.TempDir(), "blink.txt")
	err := asciianime.RenderScene(t.Context(), blink, out,
		asciianime.WithSize(4, 2), asciianime.WithFPS(2), asciianime.WithDuration(2*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	frames := strings.Split(string(data), "\f\n")
	want := []string{"*   \n    \n", "    \n    \n", "*   \n    \n", "    \n    \n"}
	if strings.Join(frames, "|") != strings.Join(want, "|") {
		t.Fatalf("frames = %q", frames)
	}
}

func TestRenderUnknownScene(t *testing.T) {
	err := asciianime.Render(t.Context(), "nope", filepath.Join(t.TempDir(), "x.mp4"))
	if !errors.Is(err, asciianime.ErrUnknownScene) {
		t.Fatalf("err = %v, want ErrUnknownScene", err)
	}
}

func TestRenderRejectsUnknownFormat(t *testing.T) {
	err := asciianime.Render(t.Context(), "warp", filepath.Join(t.TempDir(), "x.avi"), asciianime.WithDuration(time.Second))
	if err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("err = %v", err)
	}
}

func TestRenderThenConvertVideo(t *testing.T) {
	needFFmpeg(t)
	dir := t.TempDir()
	video := filepath.Join(dir, "tree.mp4")
	err := asciianime.Render(t.Context(), "christmas", video,
		asciianime.WithSize(40, 15), asciianime.WithFPS(10), asciianime.WithDuration(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	info, err := ffmpeg.Probe(t.Context(), video)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != 40*7 || info.Height != 15*13-1 || info.FPS != 10 {
		t.Fatalf("probe = %+v", info)
	}

	text := filepath.Join(dir, "tree.txt")
	var lastDone, lastTotal int
	track := asciianime.WithProgress(func(done, total int) { lastDone, lastTotal = done, total })
	if err := asciianime.Convert(t.Context(), video, text, asciianime.WithSize(30, 0), track); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(text)
	if err != nil {
		t.Fatal(err)
	}
	frames := strings.Split(string(data), "\f\n")
	if len(frames) != 10 {
		t.Fatalf("got %d frames, want 10", len(frames))
	}
	if lastDone != 10 || lastTotal != 10 {
		t.Errorf("progress ended at %d/%d, want 10/10", lastDone, lastTotal)
	}
	lines := strings.Split(strings.TrimSuffix(frames[0], "\n"), "\n")
	if len(lines[0]) != 30 || strings.TrimSpace(frames[0]) == "" {
		t.Fatalf("first frame looks wrong:\n%s", frames[0])
	}
}

func TestConvertCopiesAudio(t *testing.T) {
	needFFmpeg(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "src.mp4")
	gen := exec.CommandContext(t.Context(), "ffmpeg", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc=size=160x90:rate=10:duration=1",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=1",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest", src)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("make test video: %v: %s", err, out)
	}
	dst := filepath.Join(dir, "ascii.mp4")
	if err := asciianime.Convert(t.Context(), src, dst, asciianime.WithSize(40, 0)); err != nil {
		t.Fatal(err)
	}
	out, err := exec.CommandContext(t.Context(), "ffprobe", "-v", "error", "-show_entries", "stream=codec_type", "-of", "csv=p=0", dst).Output()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Fields(string(out)); len(got) != 2 || got[1] != "audio" {
		t.Fatalf("streams = %q, want video and audio", got)
	}
}

func TestConvertStillPrintsOnce(t *testing.T) {
	hideFFmpeg(t)
	path := filepath.Join(t.TempDir(), "white.png")
	writeWhitePNG(t, path)

	var buf bytes.Buffer
	if err := asciianime.Convert(t.Context(), path, "", asciianime.WithOutput(&buf), asciianime.WithSize(20, 0), asciianime.WithMono()); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(buf.String(), "\n"); n != 5 {
		t.Errorf("got %d rows, want 5", n)
	}
	if !strings.Contains(buf.String(), "@@@@") || strings.Contains(buf.String(), "\x1b[?1049h") {
		t.Errorf("still image should print plain colored text once: %q", buf.String())
	}
}

func TestConvertStillToTextWithoutFFmpeg(t *testing.T) {
	hideFFmpeg(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "white.png")
	writeWhitePNG(t, src)
	dst := filepath.Join(dir, "white.txt")
	if err := asciianime.Convert(t.Context(), src, dst, asciianime.WithSize(20, 0), asciianime.WithMono()); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "@@@@") {
		t.Fatalf("still text export looks wrong:\n%s", data)
	}
}

func TestConvertVideoWithoutFFmpeg(t *testing.T) {
	hideFFmpeg(t)
	path := filepath.Join(t.TempDir(), "clip.mp4")
	if err := os.WriteFile(path, []byte("not really a video"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := asciianime.Convert(t.Context(), path, "", asciianime.WithOutput(&bytes.Buffer{}))
	if err == nil || !errors.Is(err, ffmpeg.ErrNotFound) {
		t.Fatalf("err = %v, want ffmpeg.ErrNotFound", err)
	}
}

func TestRenderVideoWithoutFFmpeg(t *testing.T) {
	hideFFmpeg(t)
	err := asciianime.Render(t.Context(), "warp", filepath.Join(t.TempDir(), "warp.mp4"),
		asciianime.WithSize(8, 4), asciianime.WithFPS(5), asciianime.WithDuration(time.Second))
	if err == nil || !errors.Is(err, ffmpeg.ErrNotFound) {
		t.Fatalf("err = %v, want ffmpeg.ErrNotFound", err)
	}
}

func TestRenderTextWithoutFFmpeg(t *testing.T) {
	hideFFmpeg(t)
	out := filepath.Join(t.TempDir(), "warp.txt")
	err := asciianime.Render(t.Context(), "warp", out,
		asciianime.WithSize(8, 4), asciianime.WithFPS(5), asciianime.WithDuration(time.Second))
	if err != nil {
		t.Fatal(err)
	}
}

func TestConvertImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 100, 50))
	for x := range 50 {
		for y := range 50 {
			img.Set(x, y, color.White)
		}
	}
	f, err := asciianime.ConvertImage(img, 20)
	if err != nil {
		t.Fatal(err)
	}
	if f.W != 20 || f.H != 5 || f.At(2, 2).Ch != '@' || f.At(18, 2).Ch != ' ' {
		t.Fatalf("got %dx%d", f.W, f.H)
	}
}

func TestConvertRefusesToOverwriteInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "same.mp4")
	if err := os.WriteFile(path, []byte("not really a video"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := asciianime.Convert(t.Context(), path, path)
	if err == nil || !strings.Contains(err.Error(), "same file") {
		t.Fatalf("err = %v, want a same-file error", err)
	}
	if data, _ := os.ReadFile(path); string(data) != "not really a video" {
		t.Error("input was modified")
	}
}
