package pipeline

import "testing"

func TestPipeline(t *testing.T) {
	words := "i (up) HAVE (low) a aPPLE (cap) and a orange and a banana"
	want := "I have an Apple and an orange and a banana"
	list, err := Process(words)
	if err != nil {
		t.Errorf("error: %v", err)
	}
	if list != want {
		t.Errorf("list %q, want %q", list, want)
	}
}
