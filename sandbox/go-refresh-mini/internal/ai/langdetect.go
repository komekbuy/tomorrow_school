package ai

import (
	"strconv"
	"strings"
)

// Функция Detect считает английские и француские слова и отдает строку про язык
func Detect(text string) string {
	english := []string{"the", "and", "of", "to", "is", "in", "you", "it", "that"}
	french := []string{"le", "la", "les", "de", "et", "un", "une", "est", "dans", "vous"}
	accents := []string{"é", "è", "à", "ç", "ô", "î", "û"}

	text = strings.ToLower(text)
	engCount := 0
	frCount := 0

	// отрезаем знаки вокург слова и сравниваем каждое слово со списками english и french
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

	// тут буквы с ударениями находим в тексте. оно относится к француским словам.
	for _, a := range accents {
		frCount = frCount + strings.Count(text, a)
	}

	// если нету слов для сравнения
	total := engCount + frCount
	if total == 0 {
		return "Language: Unknown"
	}

	// определяем какие слова больше англ или франц, и считаем в процентном соотнашении
	name := "English"
	winner := engCount
	if frCount > engCount {
		name = "French"
		winner = frCount
	}
	percent := (winner*100 + total/2) / total
	return "Language: " + name + " (" + strconv.Itoa(percent) + "%)"
}
