package ai

import "testing"

func TestDetect(t *testing.T) {
	text := "the menu is in the café and the prices are à la carte"
	want := "Language: English (67%)"
	got := Detect(text)
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	text = "hello world"
	want = "Language: Unknown"
	got = Detect(text)
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
