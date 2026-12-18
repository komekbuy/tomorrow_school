package numbers

import (
	"strings"
	"testing"
)

func TestConvert(t *testing.T) {
	words := strings.Fields("I have 101 (bin) cats and 1E (hex) dogs")
	want := "I have 5 (bin) cats and 30 (hex) dogs"
	list, err := Convert(words)
	if err != nil {
		t.Errorf("error: %v", err)
	}
	got := strings.Join(list, " ")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
