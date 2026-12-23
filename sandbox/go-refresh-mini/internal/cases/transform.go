package cases

import (
	"strconv"
	"strings"
)

// данная функция исправляет слова перед тегом: (up) - слово перед ним большими буквами, (low) - маленькими, (cap) - первая буква с большой, (up, n) - слова большими буквами n - сколько слов, (low, n) слова маленькими буквами n - сколько слов, (cap, n) - первая буква с большой n - сколько слов.
func Transform(words []string) ([]string, error) {
	// Guards: a tag with no word before it, an empty word or a tag without a number is skipped, not a crash.
	// Защиты: тег без слова перед ним, пустое слово или тег без числа пропускаем, а не падаем.
	for i, w := range words {
		if w == "(up)" && i > 0 {
			words[i-1] = strings.ToUpper(words[i-1])
		}
		if w == "(low)" && i > 0 {
			words[i-1] = strings.ToLower(words[i-1])
		}
		if w == "(cap)" && i > 0 && words[i-1] != "" {
			prev := words[i-1]
			words[i-1] = strings.ToUpper(prev[:1]) + strings.ToLower(prev[1:])
		}
		if w == "(up," && i+1 < len(words) {
			num := strings.TrimSuffix(words[i+1], ")")
			n, err := strconv.Atoi(num)
			if err != nil {
				return nil, err
			}
			for j := 1; j <= n && i-j >= 0; j++ {
				words[i-j] = strings.ToUpper(words[i-j])
			}
			words[i+1] = ""
		}
		if w == "(low," && i+1 < len(words) {
			num := strings.TrimSuffix(words[i+1], ")")
			n, err := strconv.Atoi(num)
			if err != nil {
				return nil, err
			}
			for j := 1; j <= n && i-j >= 0; j++ {
				words[i-j] = strings.ToLower(words[i-j])
			}
			words[i+1] = ""
		}
		if w == "(cap," && i+1 < len(words) {
			num := strings.TrimSuffix(words[i+1], ")")
			n, err := strconv.Atoi(num)
			if err != nil {
				return nil, err
			}
			for j := 1; j <= n && i-j >= 0; j++ {
				prev := words[i-j]
				if prev != "" {
					words[i-j] = strings.ToUpper(prev[:1]) + strings.ToLower(prev[1:])
				}
			}
			words[i+1] = ""
		}
	}
	return words, nil
}
