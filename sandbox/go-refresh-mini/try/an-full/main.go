// Step 8 of the go-refresh ladder: (low, N), (cap, N) and the article a → an
// Ступень 8 лесенки go-refresh: (low, N), (cap, N) и артикль a → an
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// Check: the command must have three words — program, input, output
	// Проверка: в команде три слова — программа, вход, выход
	if len(os.Args) != 3 {
		fmt.Println("error: <in> <out>")
		return
	}

	// Names: which file to read and which file to write
	// Имена: какой файл читать и в какой писать
	input := os.Args[1]
	output := os.Args[2]

	// Read the input file
	// Прочитать входной файл
	data, err := os.ReadFile(input)
	if err != nil {
		fmt.Println("error", err)
		return
	}

	// Bytes to text, so we can edit it
	// Байты в текст, чтобы можно было править
	text := string(data)

	// Words: cut the text into words by spaces
	// Слова: порезать текст на слова по пробелам
	words := strings.Fields(text)

	// Tags: on a tag, change the word (or words) before it
	// Теги: на теге поменять слово (или слова) перед ним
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

		// (up, N): Fields cut the tag in two — "(up," here, "N)" in the next cell
		// (up, N): Fields разрезал тег на два — "(up," здесь, "N)" в следующей ячейке
		if w == "(up," {
			// The number: cut off ")", then text to number
			// Число: отрезать ")", потом текст в число
			num := strings.TrimSuffix(words[i+1], ")")
			n, err := strconv.Atoi(num)
			if err != nil {
				fmt.Println("error", err)
				return
			}

			// Back from the tag by n words, but not past the start of the list
			// Назад от тега на n слов, но не дальше начала списка
			for j := 1; j <= n && i-j >= 0; j++ {
				words[i-j] = strings.ToUpper(words[i-j])
			}

			// The number is used up — empty its cell, so the filter drops it
			// Число отработало — опустошить его ячейку, чтобы фильтр её выбросил
			words[i+1] = ""
		}

		// (low, N): the same as (up, N), but the words become lowercase
		// (low, N): то же, что (up, N), но слова становятся маленькими
		if w == "(low," { // ← НОВОЕ
			num := strings.TrimSuffix(words[i+1], ")") // ← НОВОЕ
			n, err := strconv.Atoi(num)                // ← НОВОЕ
			if err != nil {                            // ← НОВОЕ
				fmt.Println("error", err) // ← НОВОЕ
				return                    // ← НОВОЕ
			} // ← НОВОЕ
			for j := 1; j <= n && i-j >= 0; j++ { // ← НОВОЕ
				words[i-j] = strings.ToLower(words[i-j]) // ← НОВОЕ
			} // ← НОВОЕ
			words[i+1] = "" // ← НОВОЕ
		} // ← НОВОЕ

		// (cap, N): the same, but each word gets a capital first letter
		// (cap, N): то же, но у каждого слова первая буква заглавная
		if w == "(cap," { // ← НОВОЕ
			num := strings.TrimSuffix(words[i+1], ")") // ← НОВОЕ
			n, err := strconv.Atoi(num)                // ← НОВОЕ
			if err != nil {                            // ← НОВОЕ
				fmt.Println("error", err) // ← НОВОЕ
				return                    // ← НОВОЕ
			} // ← НОВОЕ
			for j := 1; j <= n && i-j >= 0; j++ { // ← НОВОЕ
				prev := words[i-j]                                                 // ← НОВОЕ
				words[i-j] = strings.ToUpper(prev[:1]) + strings.ToLower(prev[1:]) // ← НОВОЕ
			} // ← НОВОЕ
			words[i+1] = "" // ← НОВОЕ
		} // ← НОВОЕ

		// (hex): the word before the tag is a hex number — replace it with a normal number
		// (hex): слово перед тегом — шестнадцатеричное число, заменить его обычным
		if w == "(hex)" {
			n, err := strconv.ParseInt(words[i-1], 16, 64)
			if err != nil {
				fmt.Println("error", err)
				return
			}
			words[i-1] = strconv.FormatInt(n, 10)
		}

		// (bin): the same, but the word is a binary number
		// (bin): то же самое, но слово — двоичное число
		if w == "(bin)" {
			n, err := strconv.ParseInt(words[i-1], 2, 64)
			if err != nil {
				fmt.Println("error", err)
				return
			}
			words[i-1] = strconv.FormatInt(n, 10)
		}
	}

	// Without tags: move every word except the tags and empty cells into result
	// Без тегов: переложить в result все слова, кроме тегов и пустых ячеек
	result := []string{}
	for _, w := range words {
		if w != "(up)" && w != "(low)" && w != "(cap)" && w != "(up," && w != "(low," && w != "(cap," && w != "" && w != "(hex)" && w != "(bin)" { // ← НОВОЕ
			result = append(result, w)
		}
	}

	// Marks: marks at the start of a word move to the end of the previous word
	// Знаки: знаки в начале слова переезжают в конец предыдущего слова
	clean := []string{}
	for _, w := range result {
		// rest is the word without the marks at its start, marks are the marks that were cut off
		// rest — слово без знаков в начале, marks — сами отрезанные знаки
		rest := strings.TrimLeft(w, ".,!?:;")
		marks := strings.TrimSuffix(w, rest)

		// There are marks and there is a previous word: glue the marks to it, keep only the rest
		// Знаки есть и есть предыдущее слово: приклеить знаки к нему, от слова оставить остаток
		if marks != "" && len(clean) > 0 {
			clean[len(clean)-1] = clean[len(clean)-1] + marks
			w = rest
		}

		// Something is left of the word: put it into clean
		// От слова что-то осталось: положить его в clean
		if w != "" {
			clean = append(clean, w)
		}
	}

	// Quotes: a lone ' sticks to the next word if it opens, to the previous word if it closes
	// Кавычки: одинокая ' прилипает к следующему слову, если открывает, и к предыдущему, если закрывает
	quoted := []string{}
	open := false
	for i, w := range clean {
		// Opening quote: glue it to the start of the next word
		// Открывающая: приклеить к началу следующего слова
		if w == "'" && open == false && i+1 < len(clean) {
			clean[i+1] = "'" + clean[i+1]
			open = true
			w = ""
		}

		// Closing quote: glue it to the end of the previous word
		// Закрывающая: приклеить к концу предыдущего слова
		if w == "'" && open == true && len(quoted) > 0 {
			quoted[len(quoted)-1] = quoted[len(quoted)-1] + "'"
			open = false
			w = ""
		}

		// The word is still here (not a quote): put it into quoted
		// Слово осталось (это не кавычка): положить его в quoted
		if w != "" {
			quoted = append(quoted, w)
		}
	}

	// Article: a before a word that starts with a vowel or h becomes an
	// Артикль: a перед словом на гласную или h становится an
	for i, w := range quoted { // ← НОВОЕ
		if strings.ToLower(w) == "a" && i+1 < len(quoted) { // ← НОВОЕ
			next := quoted[i+1]                    // ← НОВОЕ
			first := strings.ToLower(next[:1])     // ← НОВОЕ
			if strings.Contains("aeiouh", first) { // ← НОВОЕ
				quoted[i] = w + "n" // ← НОВОЕ
			} // ← НОВОЕ
		} // ← НОВОЕ
	} // ← НОВОЕ

	// Glue: join the words back into text with a space between them
	// Склейка: собрать слова обратно в текст, между ними пробел
	text = strings.Join(quoted, " ")

	// Write the text to the output file
	// Записать текст в выходной файл
	err = os.WriteFile(output, []byte(text), 0644)
	if err != nil {
		fmt.Println("error", err)
		return
	}
}
