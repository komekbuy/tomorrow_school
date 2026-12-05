// Step 4 of the go-refresh ladder: (up, N) — capitals for N words before the tag, the whole program
// Ступень 4 лесенки go-refresh: (up, N) — заглавными N слов перед тегом, программа целиком
package main

import (
	"fmt"
	"os"
	"strconv" // ← НОВОЕ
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
		if w == "(up," { // ← НОВОЕ
			// The number: cut off ")", then text to number
			// Число: отрезать ")", потом текст в число
			num := strings.TrimSuffix(words[i+1], ")") // ← НОВОЕ
			n, err := strconv.Atoi(num)                // ← НОВОЕ
			if err != nil {                            // ← НОВОЕ
				fmt.Println("error", err) // ← НОВОЕ
				return                    // ← НОВОЕ
			} // ← НОВОЕ

			// Back from the tag by n words, but not past the start of the list
			// Назад от тега на n слов, но не дальше начала списка
			for j := 1; j <= n && i-j >= 0; j++ { // ← НОВОЕ
				words[i-j] = strings.ToUpper(words[i-j]) // ← НОВОЕ
			} // ← НОВОЕ

			// The number is used up — empty its cell, so the filter drops it
			// Число отработало — опустошить его ячейку, чтобы фильтр её выбросил
			words[i+1] = "" // ← НОВОЕ
		} // ← НОВОЕ
	}

	// Without tags: move every word except the tags and empty cells into result
	// Без тегов: переложить в result все слова, кроме тегов и пустых ячеек
	result := []string{}
	for _, w := range words {
		if w != "(up)" && w != "(low)" && w != "(cap)" && w != "(up," && w != "" { // ← НОВОЕ
			result = append(result, w)
		}
	}

	// Glue: join the words back into text with a space between them
	// Склейка: собрать слова обратно в текст, между ними пробел
	text = strings.Join(result, " ")

	// Write the text to the output file
	// Записать текст в выходной файл
	err = os.WriteFile(output, []byte(text), 0644)
	if err != nil {
		fmt.Println("error", err)
		return
	}
}
