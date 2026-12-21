// Package asciianime plays colorful ASCII animations in the terminal, exports
// them to video, and converts videos or images into ASCII art.
//
//	ctx := context.Background()
//	asciianime.Play(ctx, "christmas")                                   // terminal
//	asciianime.Render(ctx, "aurora", "aurora.mp4", asciianime.WithDuration(10*time.Second))
//	asciianime.Convert(ctx, "input.mp4", "ascii.mp4")                   // video -> ASCII video
//
// Custom scenes implement Scene, or wrap a function with SceneFunc, and are
// passed to PlayScene / RenderScene. The subpackages (frame, scene, convert,
// render, anim, ffmpeg) expose the lower-level building blocks.
package asciianime

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"time"

	"github.com/ryomak/ascii-anime/anim"
	"github.com/ryomak/ascii-anime/convert"
	"github.com/ryomak/ascii-anime/ffmpeg"
	"github.com/ryomak/ascii-anime/frame"
	"github.com/ryomak/ascii-anime/render"
	"github.com/ryomak/ascii-anime/scene"
	"github.com/ryomak/ascii-anime/seq"
)

type (
	// Scene draws one frame at t seconds; see package scene.
	Scene = scene.Scene
	// SceneFunc adapts a render function into a Scene.
	SceneFunc = scene.Func
	// Frame is a grid of colored characters; see package frame.
	Frame = frame.Frame
)

// ErrUnknownScene is returned for scene names that are not built in.
var ErrUnknownScene = scene.ErrUnknown

const (
	defaultFPS      = 20
	defaultDuration = 10 * time.Second
)

// Scenes lists the built-in scenes.
func Scenes() []Scene { return scene.All() }

// Play shows a built-in scene in the terminal until ctx is canceled (or the
// WithDuration limit passes).
func Play(ctx context.Context, name string, opts ...Option) error {
	s, err := scene.Get(name)
	if err != nil {
		return err
	}
	return PlayScene(ctx, s, opts...)
}

// PlayScene shows any Scene in the terminal.
func PlayScene(ctx context.Context, s Scene, opts ...Option) error {
	c := newConfig(opts)
	tw, th, ok := terminalSize(c.out)
	if !ok {
		tw, th = 80, 24
	}
	so := anim.SceneOptions{Width: or(c.width, tw), Height: or(c.height, th), FPS: or(c.fps, defaultFPS), Duration: c.duration}
	return anim.Play(ctx, c.out, anim.FromScene(s, so), so.FPS)
}

// Render exports a built-in scene to output (.mp4 .gif .webm .mov .txt .ans).
// The default size is 120x40 characters for 10 seconds.
func Render(ctx context.Context, name, output string, opts ...Option) error {
	s, err := scene.Get(name)
	if err != nil {
		return err
	}
	return RenderScene(ctx, s, output, opts...)
}

// RenderScene exports any Scene to output.
func RenderScene(ctx context.Context, s Scene, output string, opts ...Option) error {
	c := newConfig(opts)
	so := anim.SceneOptions{Width: or(c.width, 120), Height: or(c.height, 40), FPS: or(c.fps, defaultFPS), Duration: or(c.duration, defaultDuration)}
	return anim.Export(ctx, output, anim.FromScene(s, so), anim.ExportOptions{FPS: so.FPS, Scale: c.scale, Progress: c.reportTo(so.FrameCount())})
}

// IsStill reports whether path looks like a single image rather than a video.
func IsStill(path string) bool {
	return convert.IsStill(path)
}

// Convert turns a video or image into ASCII art. With an output path it
// writes a file (video audio is copied by default); with output == "" it
// plays the video in the terminal, or prints an image once. Still images
// are read without ffmpeg. Video files, and any video output, need ffmpeg
// (and ffprobe) on PATH.
func Convert(ctx context.Context, input, output string, opts ...Option) error {
	c := newConfig(opts)
	if err := checkDistinct(input, output); err != nil {
		return err
	}
	info, err := probeInput(ctx, input)
	if err != nil {
		return err
	}
	vo := c.videoOptions(info, output == "")
	src := convert.Video(ctx, input, vo)
	switch {
	case output != "":
		audio := input
		if c.noAudio || IsStill(input) {
			audio = ""
		}
		total := int(math.Round(info.Duration * vo.FPS))
		if IsStill(input) {
			total = 1
		}
		return anim.Export(ctx, output, src, anim.ExportOptions{FPS: vo.FPS, Scale: c.scale, AudioFrom: audio, Progress: c.reportTo(total)})
	case IsStill(input):
		return printFirst(c, src)
	default:
		return anim.Play(ctx, c.out, src, vo.FPS)
	}
}

func probeInput(ctx context.Context, input string) (ffmpeg.Info, error) {
	if IsStill(input) {
		w, h, err := convert.StillSize(input)
		if err != nil {
			return ffmpeg.Info{}, err
		}
		return ffmpeg.Info{Width: w, Height: h}, nil
	}
	return ffmpeg.Probe(ctx, input)
}

// checkDistinct stops Convert from truncating its own input, which ffmpeg
// would do before the decoder finished reading it.
func checkDistinct(input, output string) error {
	if output == "" {
		return nil
	}
	in, errIn := os.Stat(input)
	out, errOut := os.Stat(output)
	if errIn == nil && errOut == nil && os.SameFile(in, out) {
		return fmt.Errorf("output %s is the same file as the input", output)
	}
	return nil
}

// reportTo adapts the user's ProgressFunc to anim's per-frame callback.
func (c config) reportTo(total int) func(int) {
	if c.progress == nil {
		return nil
	}
	return func(done int) { c.progress(done, max(total, 0)) }
}

func (c config) videoOptions(info ffmpeg.Info, toTerminal bool) convert.VideoOptions {
	cols, maxRows := c.width, c.height
	if tw, th, ok := terminalSize(c.out); ok && toTerminal {
		cols, maxRows = or(cols, tw), or(maxRows, th)
	}
	cols, rows := convert.GridSize(info.Width, info.Height, or(cols, 120), maxRows)
	return convert.VideoOptions{Options: c.convert, Cols: cols, Rows: rows, FPS: or(c.fps, math.Min(30, or(info.FPS, 24)))}
}

func printFirst(c config, src anim.Source) error {
	for f, err := range seq.Take(src, 1) {
		if err != nil {
			return err
		}
		return render.ANSI(c.out, f)
	}
	return errors.New("no image decoded")
}

// ConvertImage turns an in-memory image into a frame cols characters wide
// (WithSize's height caps the rows). Print it with render.ANSI or render.Plain.
func ConvertImage(img image.Image, cols int, opts ...Option) (*Frame, error) {
	c := newConfig(opts)
	return convert.Fit(img, cols, c.height, c.convert)
}
