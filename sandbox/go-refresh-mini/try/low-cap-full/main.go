// Step 3 of the go-refresh ladder: the (up), (low) and (cap) tags, the whole program
// Ступень 3 лесенки go-refresh: теги (up), (low) и (cap), программа целиком
package main

import (
	"fmt"
	"os"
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

	// Tags: on a tag, change the word before it
	// Теги: на теге поменять слово перед ним
	for i, w := range words {
		if w == "(up)" {
			words[i-1] = strings.ToUpper(words[i-1])
		}
		if w == "(low)" { // ← НОВОЕ
			words[i-1] = strings.ToLower(words[i-1]) // ← НОВОЕ
		} // ← НОВОЕ
		if w == "(cap)" { // ← НОВОЕ
			prev := words[i-1]                                                 // ← НОВОЕ
			words[i-1] = strings.ToUpper(prev[:1]) + strings.ToLower(prev[1:]) // ← НОВОЕ
		} // ← НОВОЕ
	}

	// Without tags: move every word except the three tags into result
	// Без тегов: переложить в result все слова, кроме трёх тегов
	result := []string{}
	for _, w := range words {
		if w != "(up)" && w != "(low)" && w != "(cap)" { // ← НОВОЕ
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
