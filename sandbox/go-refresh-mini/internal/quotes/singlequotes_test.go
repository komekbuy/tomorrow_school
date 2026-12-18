package quotes

import (
	"strings"
	"testing"
)

func TestSingle(t *testing.T) {
	words := strings.Fields("I said ' I believe you '")
	want := "I said 'I believe you'"
	got := strings.Join(Single(words), " ")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
