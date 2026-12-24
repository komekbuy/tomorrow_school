package pipeline

import (
	"go-refresh-mini/internal/cases"
	"go-refresh-mini/internal/numbers"
	"strconv"
	"strings"
)

// Tags handles all tags in one pass. A tag changes the words already in result and is never added there itself.
// Функция обрабатывает все теги за один проход. Тег меняет слова, которые уже лежат в result, а сам туда не попадает.
func Tags(words []string) ([]string, error) {
	result := []string{}
	// The tag waiting for its number: after "(up," the next word is "2)".
	// Тег, который ждёт своё число: после "(up," следующее слово "2)".
	tag := ""
	for _, w := range words {
		if tag != "" {
			n, err := strconv.Atoi(strings.TrimSuffix(w, ")"))
			if err != nil {
				return nil, err
			}
			result = cases.Transform(result, tag, n)
			tag = ""
			w = ""
		}
		if w == "(up," || w == "(low," || w == "(cap," {
			tag = strings.Trim(w, "(,")
			w = ""
		}
		if w == "(up)" || w == "(low)" || w == "(cap)" {
			result = cases.Transform(result, strings.Trim(w, "()"), 1)
			w = ""
		}
		if w == "(hex)" || w == "(bin)" {
			base := 16
			if w == "(bin)" {
				base = 2
			}
			list, err := numbers.Convert(result, base)
			if err != nil {
				return nil, err
			}
			result = list
			w = ""
		}
		if w != "" {
			result = append(result, w)
		}
	}
	return result, nil
}
