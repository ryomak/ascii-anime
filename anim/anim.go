// Package anim connects frame sources (scenes, converted videos) to outputs
// (the terminal, video files, text files).
package anim

import (
	"iter"
	"math"
	"time"

	"github.com/ryomak/ascii-anime/frame"
	"github.com/ryomak/ascii-anime/scene"
)

// Source is a finite or endless stream of frames.
type Source = iter.Seq2[*frame.Frame, error]

// SceneOptions configures FromScene.
type SceneOptions struct {
	Width, Height int
	FPS           float64
	// Duration limits the stream; 0 means endless.
	Duration time.Duration
}

// FromScene samples s at a fixed frame rate.
func FromScene(s scene.Scene, opts SceneOptions) Source {
	return func(yield func(*frame.Frame, error) bool) {
		total := math.MaxInt
		if opts.Duration > 0 {
			total = int(math.Round(opts.Duration.Seconds() * opts.FPS))
		}
		for i := range total {
			if !yield(s.Render(float64(i)/opts.FPS, opts.Width, opts.Height), nil) {
				return
			}
		}
	}
}
