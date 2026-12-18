package punct

import (
	"strings"
	"testing"
)

func TestSpacing(t *testing.T) {
	words := strings.Fields("I love my daughters , and I love my son !")
	want := "I love my daughters, and I love my son!"
	got := strings.Join(Spacing(words), " ")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
