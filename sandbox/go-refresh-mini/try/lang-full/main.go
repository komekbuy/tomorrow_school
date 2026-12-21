package main

import (
	"fmt"
	"math"
	"os"
	"strings"
)

// Detect counts English and French signals and returns one line about the language.
// Detect считает английские и французские сигналы и отдаёт одну строку про язык.
func Detect(text string) string {
	english := []string{"the", "and", "of", "to", "is", "in", "you", "it", "that"}
	french := []string{"le", "la", "les", "de", "et", "un", "une", "est", "dans", "vous"}

	text = strings.ToLower(text)
	engCount := 0
	frCount := 0

	// Signal words: whole words only, punctuation around a word does not count.
	// Слова-сигналы: только целые слова, знаки вокруг слова не мешают.
	for _, w := range strings.Fields(text) {
		w = strings.Trim(w, ".,!?:;'\"")
		for _, e := range english {
			if w == e {
				engCount++
			}
		}
		for _, f := range french {
			if w == f {
				frCount++
			}
		}
	}

	// Accented letters anywhere in the text are French signals.
	// Буквы с ударением в любом месте текста — французские сигналы.
	for _, r := range text {
		if strings.ContainsRune("éèàçôîû", r) {
			frCount++
		}
	}

	total := engCount + frCount
	if total == 0 {
		return "Language: Unknown"
	}
	if engCount >= frCount {
		percent := int(math.Round(float64(engCount*100) / float64(total)))
		return fmt.Sprintf("Language: English (%d%%)", percent)
	}
	percent := int(math.Round(float64(frCount*100) / float64(total)))
	return fmt.Sprintf("Language: French (%d%%)", percent)
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("error: <file>")
		return
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("error", err)
		return
	}
	fmt.Println(Detect(string(data)))
}
