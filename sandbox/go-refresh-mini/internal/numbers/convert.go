package numbers

import "strconv"

// данная функция переводит шестнадцатеричное и двоичное число в обчные числа
func Convert(words []string) ([]string, error) {
	for i, w := range words {
		if w == "(hex)" {
			n, err := strconv.ParseInt(words[i-1], 16, 64)
			if err != nil {
				return nil, err
			}
			words[i-1] = strconv.FormatInt(n, 10)
		}
		if w == "(bin)" {
			n, err := strconv.ParseInt(words[i-1], 2, 64)
			if err != nil {
				return nil, err
			}
			words[i-1] = strconv.FormatInt(n, 10)
		}
	}
	return words, nil
}
