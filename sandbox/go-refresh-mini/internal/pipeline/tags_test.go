package pipeline

import (
	"strings"
	"testing"
)

func TestTags(t *testing.T) {
	// Each case: the input text and the expected text without tags.
	// Каждый случай: входной текст и ожидаемый текст без тегов.
	tests := []struct {
		text string
		want string
	}{
		{"1E (hex) files (up, 2)", "30 FILES"},
		{"10 (bin) big files (up, 3)", "2 BIG FILES"},
		{"it was (up) good news (cap, 3)", "it Was Good News"},
		{"so very (low) EXCITING (up, 2) (low, 1)", "so VERY exciting"},
		{"une école (cap)", "une École"},
		{"(up) hello", "hello"},
		{"(hex) hello", "hello"},
		{"hello (up,", "hello"},
	}
	for _, test := range tests {
		list, err := Tags(strings.Fields(test.text))
		if err != nil {
			t.Errorf("error: %v", err)
		}
		got := strings.Join(list, " ")
		if got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}
