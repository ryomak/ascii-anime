// Package seq has generic helpers for fallible streams, iter.Seq2[T, error].
// A stream ends after the first non-nil error.
package seq

import (
	"context"
	"iter"
)

// Map applies fn to every value of src, passing errors through.
func Map[A, B any](src iter.Seq2[A, error], fn func(A) B) iter.Seq2[B, error] {
	return func(yield func(B, error) bool) {
		for a, err := range src {
			if err != nil {
				var zero B
				yield(zero, err)
				return
			}
			if !yield(fn(a), nil) {
				return
			}
		}
	}
}

// Take stops src after n values.
func Take[T any](src iter.Seq2[T, error], n int) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		if n <= 0 {
			return
		}
		i := 0
		for v, err := range src {
			if !yield(v, err) || err != nil {
				return
			}
			if i++; i >= n {
				return
			}
		}
	}
}

// WithContext ends src with ctx.Err() once ctx is done.
func WithContext[T any](ctx context.Context, src iter.Seq2[T, error]) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for v, err := range src {
			if ctxErr := ctx.Err(); ctxErr != nil {
				var zero T
				yield(zero, ctxErr)
				return
			}
			if !yield(v, err) {
				return
			}
		}
	}
}

// Collect gathers every value of src, stopping at the first error.
func Collect[T any](src iter.Seq2[T, error]) ([]T, error) {
	var out []T
	for v, err := range src {
		if err != nil {
			return out, err
		}
		out = append(out, v)
	}
	return out, nil
}
