// Package scene provides built-in animated ASCII scenes.
//
// A Scene is a pure function of time: Render(t, w, h) always returns the same
// frame for the same arguments, which makes scenes easy to seek, test and
// export at any frame rate.
package scene

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/ryomak/ascii-anime/frame"
)

// Scene draws one frame of an animation at t seconds for a w x h grid.
type Scene interface {
	Name() string
	Description() string
	Render(t float64, w, h int) *frame.Frame
}

// Func adapts a plain render function into a Scene.
type Func struct {
	ID   string
	Desc string
	Fn   func(t float64, w, h int) *frame.Frame
}

func (s Func) Name() string                            { return s.ID }
func (s Func) Description() string                     { return s.Desc }
func (s Func) Render(t float64, w, h int) *frame.Frame { return s.Fn(t, w, h) }

var builtins = []Scene{
	Func{ID: "christmas", Desc: "雪の降る夜のクリスマスツリー", Fn: christmas},
	Func{ID: "aurora", Desc: "湖に映るオーロラと山並み", Fn: aurora},
	Func{ID: "fireflies", Desc: "月夜の森を舞う蛍", Fn: fireflies},
	Func{ID: "moonsea", Desc: "流れ星と月光の海", Fn: moonsea},
	Func{ID: "warp", Desc: "色とりどりの星の中をワープ", Fn: warp},
}

// All returns the built-in scenes sorted by name.
func All() []Scene {
	return slices.SortedFunc(slices.Values(builtins), func(a, b Scene) int {
		return cmp.Compare(a.Name(), b.Name())
	})
}

// ErrUnknown is returned by Get for names that are not built in.
var ErrUnknown = errors.New("unknown scene")

// Get looks up a built-in scene by name.
func Get(name string) (Scene, error) {
	i := slices.IndexFunc(builtins, func(s Scene) bool { return s.Name() == name })
	if i < 0 {
		return nil, fmt.Errorf("%w %q", ErrUnknown, name)
	}
	return builtins[i], nil
}
