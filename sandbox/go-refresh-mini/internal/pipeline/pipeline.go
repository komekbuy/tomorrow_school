package pipeline

import (
	"go-refresh-mini/internal/cases"
	"go-refresh-mini/internal/grammar"
	"go-refresh-mini/internal/numbers"
	"go-refresh-mini/internal/punct"
	"go-refresh-mini/internal/quotes"
	"strings"
)

func Process(text string) (string, error) {
	words := strings.Fields(text)

	words, err := cases.Transform(words)
	if err != nil {
		return "", err
	}
	words, err = numbers.Convert(words)
	if err != nil {
		return "", err
	}

	result := []string{}
	for _, w := range words {
		if w != "(up)" && w != "(low)" && w != "(cap)" && w != "(up," && w != "(low," && w != "(cap," && w != "" && w != "(hex)" && w != "(bin)" {
			result = append(result, w)
		}
	}

	clean := punct.Spacing(result)

	quoted := quotes.Single(clean)

	quoted = grammar.Articles(quoted)

	text = strings.Join(quoted, " ")

	return text, nil
}
