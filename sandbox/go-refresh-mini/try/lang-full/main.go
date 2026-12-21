package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Detect counts English and French signals and returns one line about the language.
// Detect считает английские и французские сигналы и отдаёт одну строку про язык.
func Detect(text string) string {
	english := []string{"the", "and", "of", "to", "is", "in", "you", "it", "that"}
	french := []string{"le", "la", "les", "de", "et", "un", "une", "est", "dans", "vous"}
	accents := []string{"é", "è", "à", "ç", "ô", "î", "û"}

	text = strings.ToLower(text)
	engCount := 0
	frCount := 0

	// Words: each whole word is compared with both lists, punctuation around it is cut off.
	// Слова: каждое целое слово сравниваем с обоими списками, знаки вокруг отрезаем.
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

	// Letters: every accented letter anywhere in the text is one more French signal.
	// Буквы: каждая буква с ударением в любом месте текста — ещё один французский сигнал.
	for _, a := range accents {
		frCount = frCount + strings.Count(text, a)
	}

	// No signals at all.
	// Сигналов нет совсем.
	total := engCount + frCount
	if total == 0 {
		return "Language: Unknown"
	}

	// Winner and its share of all signals, rounded to a whole number.
	// Победитель и его доля от всех сигналов, округлённая до целого.
	name := "English"
	winner := engCount
	if frCount > engCount {
		name = "French"
		winner = frCount
	}
	percent := (winner*100 + total/2) / total
	return "Language: " + name + " (" + strconv.Itoa(percent) + "%)"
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
