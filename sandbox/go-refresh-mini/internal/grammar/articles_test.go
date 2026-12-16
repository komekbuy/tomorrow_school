package grammar

import (
	"strings"
	"testing"
)

func TestArticles(t *testing.T) {
	words := strings.Fields("I have a apple and a orange and a banana")
	want := "I have an apple and an orange and a banana"
	got := strings.Join(Articles(words), " ")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
