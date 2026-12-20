package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	asciianime "github.com/ryomak/ascii-anime"
	"github.com/ryomak/ascii-anime/anim"
)

func runList(stdout io.Writer) error {
	tw := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	for _, s := range asciianime.Scenes() {
		fmt.Fprintf(tw, "%s\t%s\n", s.Name(), s.Description())
	}
	return tw.Flush()
}

type sceneFlags struct {
	width, height int
	fps           float64
	duration      time.Duration
}

func (sf *sceneFlags) register(fs *flag.FlagSet, sizeHelp string, defDur time.Duration) {
	fs.IntVar(&sf.width, "w", 0, "width in characters "+sizeHelp)
	fs.IntVar(&sf.height, "h", 0, "height in characters "+sizeHelp)
	fs.Float64Var(&sf.fps, "fps", 20, "frames per second")
	fs.DurationVar(&sf.duration, "d", defDur, "duration (0 = until Ctrl-C)")
}

func (sf *sceneFlags) validate() error {
	return errors.Join(
		checkRange("w", float64(sf.width), 0, 1000),
		checkRange("h", float64(sf.height), 0, 500),
		checkRange("fps", sf.fps, 1, 120),
		checkRange("d", sf.duration.Seconds(), 0, 3600),
	)
}

func (sf *sceneFlags) options() []asciianime.Option {
	return []asciianime.Option{
		asciianime.WithSize(sf.width, sf.height),
		asciianime.WithFPS(sf.fps),
		asciianime.WithDuration(sf.duration),
	}
}

func runPlay(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("play", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var sf sceneFlags
	sf.register(fs, "(default: terminal size)", 0)
	name, err := parseInterspersed(fs, args)
	if err != nil {
		return err
	}
	if err := sf.validate(); err != nil {
		return err
	}
	return withSceneHint(asciianime.Play(ctx, name, append(sf.options(), asciianime.WithOutput(stdout))...))
}

func runRender(ctx context.Context, args []string, stderr io.Writer) error {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var sf sceneFlags
	sf.register(fs, "(default: 120x40)", 10*time.Second)
	out := fs.String("o", "", "output file (.mp4 .gif .webm .mov .txt .ans)")
	scale := fs.Int("scale", 1, "pixel scale of each character (video only)")
	name, err := parseInterspersed(fs, args)
	if err != nil {
		return err
	}
	if err := errors.Join(sf.validate(), checkRange("scale", float64(*scale), 1, 8), requireOutput(*out)); err != nil {
		return err
	}
	if sf.duration == 0 {
		return errors.New("-d must be greater than 0 for render")
	}
	total := anim.SceneOptions{FPS: sf.fps, Duration: sf.duration}.FrameCount()
	opts := append(sf.options(), asciianime.WithScale(*scale), asciianime.WithProgress(progress(stderr, total)))
	if err := withSceneHint(asciianime.Render(ctx, name, *out, opts...)); err != nil {
		fmt.Fprintln(stderr)
		return err
	}
	fmt.Fprintf(stderr, "\nwrote %s\n", *out)
	return nil
}

func withSceneHint(err error) error {
	if errors.Is(err, asciianime.ErrUnknownScene) {
		return fmt.Errorf("%w (run \"ascii-anime list\")", err)
	}
	return err
}

func requireOutput(path string) error {
	if path == "" {
		return errors.New("-o is required")
	}
	return nil
}

func progress(w io.Writer, total int) func(int) {
	return func(n int) {
		if total > 0 {
			fmt.Fprintf(w, "\rrendering %d/%d frames", n, total)
			return
		}
		fmt.Fprintf(w, "\rrendering %d frames", n)
	}
}
