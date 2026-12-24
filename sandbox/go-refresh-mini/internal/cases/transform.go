package cases

import "strings"

// Transform changes the last n words of the list: up, low or cap.
// Функция меняет последние n слов списка: up - все буквы большие, low - маленькие, cap - большая только первая.
func Transform(words []string, tag string, n int) []string {
	// Go back from the end of the list, but never past its first word.
	// Идём от конца списка назад, но не дальше первого слова.
	for j := 1; j <= n && len(words)-j >= 0; j++ {
		i := len(words) - j
		if tag == "up" {
			words[i] = strings.ToUpper(words[i])
		}
		if tag == "low" {
			words[i] = strings.ToLower(words[i])
		}
		if tag == "cap" {
			// Runes are whole letters: "é" takes two bytes, but it is one rune.
			// Руны - это целые буквы: "é" занимает два байта, но это одна руна.
			letters := []rune(words[i])
			words[i] = strings.ToUpper(string(letters[:1])) + strings.ToLower(string(letters[1:]))
		}
	}
	return words
}
