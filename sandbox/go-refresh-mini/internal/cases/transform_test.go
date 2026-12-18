package cases

import (
	"strings"
	"testing"
)

func TestTransform(t *testing.T) {
	words := strings.Fields("i (up) HAVE (low) wife (cap)")
	want := "I (up) have (low) Wife (cap)"
	list, err := Transform(words)
	if err != nil {
		t.Errorf("error: %v", err)
	}
	got := strings.Join(list, " ")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
