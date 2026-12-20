package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	asciianime "github.com/ryomak/ascii-anime"
	"github.com/ryomak/ascii-anime/convert"
)

type convertFlags struct {
	out, charset string
	mode         string
	cols, rows   int
	fps          float64
	scale        int
	mono, invert bool
	bgLevel      float64
	noAudio      bool
}

func (cf *convertFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&cf.out, "o", "", "output file (.mp4 .gif .webm .mov .txt .ans); omit to show in the terminal")
	fs.IntVar(&cf.cols, "cols", 0, "width in characters (default: terminal width, or 120 for files)")
	fs.IntVar(&cf.rows, "rows", 0, "maximum height in characters (default: terminal height)")
	fs.Float64Var(&cf.fps, "fps", 0, "frame rate (default: source rate, capped at 30)")
	fs.IntVar(&cf.scale, "scale", 1, "pixel scale of each character (video output only)")
	fs.StringVar(&cf.mode, "mode", "shape", `"shape" (best-fitting ASCII glyph, 2 colors), "ascii" (brightness only), "block" (▀, 2 pixels per cell) or "braille" (2x4 dots per cell)`)
	fs.StringVar(&cf.charset, "charset", "standard", `"standard", "detailed", or a custom dark-to-bright string`)
	fs.BoolVar(&cf.mono, "mono", false, "white glyphs instead of source colors")
	fs.BoolVar(&cf.invert, "invert", false, "invert brightness (for light backgrounds)")
	fs.Float64Var(&cf.bgLevel, "bg-level", convert.DefaultBackgroundLevel, "brightness of the source colors behind glyphs, 0 (black) to 1 (full); ignored by block mode")
	fs.BoolVar(&cf.noAudio, "no-audio", false, "do not copy audio into the output video")
}

func (cf *convertFlags) validate() error {
	_, modeErr := convert.ParseMode(cf.mode)
	return errors.Join(
		modeErr,
		checkRange("cols", float64(cf.cols), 0, 1000),
		checkRange("rows", float64(cf.rows), 0, 500),
		checkRange("fps", cf.fps, 0, 120),
		checkRange("scale", float64(cf.scale), 1, 8),
		checkRange("bg-level", cf.bgLevel, 0, 1),
	)
}

func (cf *convertFlags) options() []asciianime.Option {
	charset := map[string]string{"standard": convert.CharsetStandard, "detailed": convert.CharsetDetailed}[cf.charset]
	mode, _ := convert.ParseMode(cf.mode)
	opts := []asciianime.Option{
		asciianime.WithMode(mode),
		asciianime.WithSize(cf.cols, cf.rows),
		asciianime.WithFPS(cf.fps),
		asciianime.WithScale(cf.scale),
		asciianime.WithBackgroundLevel(cf.bgLevel),
		asciianime.WithCharset(or(charset, cf.charset)),
	}
	flags := []struct {
		on  bool
		opt asciianime.Option
	}{
		{cf.mono, asciianime.WithMono()},
		{cf.invert, asciianime.WithInvert()},
		{cf.noAudio, asciianime.WithoutAudio()},
	}
	for _, f := range flags {
		if f.on {
			opts = append(opts, f.opt)
		}
	}
	return opts
}

func runConvert(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("convert", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var cf convertFlags
	cf.register(fs)
	input, err := parseInterspersed(fs, args)
	if err != nil {
		return err
	}
	if err := cf.validate(); err != nil {
		return err
	}
	if _, err := os.Stat(input); err != nil {
		return fmt.Errorf("input: %w", err)
	}
	opts := append(cf.options(), asciianime.WithOutput(stdout))
	if cf.out == "" {
		return asciianime.Convert(ctx, input, "", opts...)
	}
	bar := startProgress(stderr, "converting "+filepath.Base(input))
	err = asciianime.Convert(ctx, input, cf.out, append(opts, asciianime.WithProgress(bar.Update))...)
	bar.Finish(err)
	if err != nil {
		return err
	}
	fmt.Fprintf(stderr, "wrote %s\n", cf.out)
	return nil
}

func or[T comparable](v, fallback T) T {
	var zero T
	if v == zero {
		return fallback
	}
	return v
}
