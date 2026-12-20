// Command ascii-anime plays colorful ASCII animations in the terminal, exports
// them to video, and converts videos or images into ASCII art.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
)

const usage = `ascii-anime - colorful ASCII animations

Usage:
  ascii-anime list                         List built-in scenes
  ascii-anime play <scene> [flags]         Play a scene in the terminal
  ascii-anime render <scene> -o FILE       Export a scene (.mp4 .gif .webm .mov .txt .ans)
  ascii-anime convert <input> [-o FILE]    Convert a video/image to ASCII (plays in terminal without -o)

Run "ascii-anime <command> -h" for flags.
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "error:", err)
		}
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return flag.ErrHelp
	}
	switch args[0] {
	case "list":
		return runList(stdout)
	case "play":
		return runPlay(ctx, args[1:], stdout, stderr)
	case "render":
		return runRender(ctx, args[1:], stderr)
	case "convert":
		return runConvert(ctx, args[1:], stdout, stderr)
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return nil
	default:
		fmt.Fprint(stderr, usage)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

// parseArgs lets flags appear before or after the single positional argument.
func parseArgs(fs *flag.FlagSet, args []string) (string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return "", err
		}
		if fs.NArg() == 0 {
			break
		}
		positional = append(positional, fs.Arg(0))
		args = fs.Args()[1:]
	}
	if len(positional) != 1 {
		fs.Usage()
		return "", fmt.Errorf("%s needs exactly one argument, got %d", fs.Name(), len(positional))
	}
	return positional[0], nil
}

func checkRange(name string, v, lo, hi float64) error {
	if v < lo || v > hi {
		return fmt.Errorf("-%s must be between %g and %g, got %g", name, lo, hi, v)
	}
	return nil
}
