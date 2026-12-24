package cases

import (
	"strings"
	"testing"
)

func TestTransform(t *testing.T) {
	// Each case: the words, the tag, how many words to change, the expected text.
	// Каждый случай: слова, тег, сколько слов менять, ожидаемый текст.
	tests := []struct {
		text string
		tag  string
		n    int
		want string
	}{
		{"so exciting", "up", 2, "SO EXCITING"},
		{"stop SHOUTING", "low", 1, "stop shouting"},
		{"the fOOLISH", "cap", 1, "the Foolish"},
		{"une école", "cap", 1, "une École"},
		{"hi there", "up", 5, "HI THERE"},
		{"", "cap", 1, ""},
	}
	for _, test := range tests {
		got := strings.Join(Transform(strings.Fields(test.text), test.tag, test.n), " ")
		if got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}
