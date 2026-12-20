package seq

import (
	"context"
	"errors"
	"iter"
	"slices"
	"testing"
)

func ints(vals []int, failAt int) iter.Seq2[int, error] {
	return func(yield func(int, error) bool) {
		for i, v := range vals {
			if i == failAt {
				yield(0, errors.New("boom"))
				return
			}
			if !yield(v, nil) {
				return
			}
		}
	}
}

func TestMapTakeCollect(t *testing.T) {
	got, err := Collect(Take(Map(ints([]int{1, 2, 3, 4}, -1), func(v int) string { return string(rune('a' + v)) }), 3))
	if err != nil || !slices.Equal(got, []string{"b", "c", "d"}) {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestErrorsStopTheStream(t *testing.T) {
	got, err := Collect(Map(ints([]int{1, 2, 3}, 2), func(v int) int { return v * 10 }))
	if err == nil || !slices.Equal(got, []int{10, 20}) {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestWithContextStops(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	n := 0
	var last error
	for _, err := range WithContext(ctx, ints([]int{1, 2, 3, 4}, -1)) {
		if err != nil {
			last = err
			continue
		}
		if n++; n == 2 {
			cancel()
		}
	}
	if n != 2 || !errors.Is(last, context.Canceled) {
		t.Fatalf("read %d values, last err %v; want 2 values then context.Canceled", n, last)
	}
}
