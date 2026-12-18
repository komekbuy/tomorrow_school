package cases

import (
	"strconv"
	"strings"
)

func Transform(words []string) ([]string, error) {
	for i, w := range words {
		if w == "(up)" {
			words[i-1] = strings.ToUpper(words[i-1])
		}
		if w == "(low)" {
			words[i-1] = strings.ToLower(words[i-1])
		}
		if w == "(cap)" {
			prev := words[i-1]
			words[i-1] = strings.ToUpper(prev[:1]) + strings.ToLower(prev[1:])
		}
		if w == "(up," {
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
		if w == "(low," {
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
		if w == "(cap," {
			num := strings.TrimSuffix(words[i+1], ")")
			n, err := strconv.Atoi(num)
			if err != nil {
				return nil, err
			}
			for j := 1; j <= n && i-j >= 0; j++ {
				prev := words[i-j]
				words[i-j] = strings.ToUpper(prev[:1]) + strings.ToLower(prev[1:])
			}
			words[i+1] = ""
		}
	}
	return words, nil
}
