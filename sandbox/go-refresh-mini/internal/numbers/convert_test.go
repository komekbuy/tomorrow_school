package numbers

import (
	"strings"
	"testing"
)

func TestConvert(t *testing.T) {
	// Each case: the words, the base, the expected text.
	// Каждый случай: слова, основание, ожидаемый текст.
	tests := []struct {
		text string
		base int
		want string
	}{
		{"I have 1E", 16, "I have 30"},
		{"I have 101", 2, "I have 5"},
		{"", 16, ""},
	}
	for _, test := range tests {
		list, err := Convert(strings.Fields(test.text), test.base)
		if err != nil {
			t.Errorf("error: %v", err)
		}
		got := strings.Join(list, " ")
		if got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}
