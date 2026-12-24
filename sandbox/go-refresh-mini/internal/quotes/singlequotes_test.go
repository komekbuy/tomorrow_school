package quotes

import (
	"strings"
	"testing"
)

func TestSingle(t *testing.T) {
	// Each case: the input text and the expected text.
	// Каждый случай: входной текст и ожидаемый текст.
	tests := []struct {
		text string
		want string
	}{
		{"I said ' I believe you '", "I said 'I believe you'"},
		{"he said ' hello ', then left", "he said 'hello', then left"},
		{"' hello ', and ' bye '.", "'hello', and 'bye'."},
	}
	for _, test := range tests {
		got := strings.Join(Single(strings.Fields(test.text)), " ")
		if got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}
