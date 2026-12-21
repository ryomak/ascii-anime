package capture

import (
	"errors"
	"testing"
)

func TestQueryUnsupportedOffBrowser(t *testing.T) {
	_, err := Query("canvas")
	if !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Query off browser: got %v, want %v", err, ErrUnsupported)
	}
}
