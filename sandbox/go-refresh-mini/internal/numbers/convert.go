package numbers

import "strconv"

// Convert turns the last word of the list into a decimal number: base 16 for (hex), base 2 for (bin).
// Функция переводит последнее слово списка в обычное число: base 16 для (hex), base 2 для (bin).
func Convert(words []string, base int) ([]string, error) {
	// No word before the tag: nothing to convert.
	// Перед тегом нет слова: переводить нечего.
	if len(words) == 0 {
		return words, nil
	}
	last := len(words) - 1
	n, err := strconv.ParseInt(words[last], base, 64)
	if err != nil {
		return nil, err
	}
	words[last] = strconv.FormatInt(n, 10)
	return words, nil
}
