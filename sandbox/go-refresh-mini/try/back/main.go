// Tool for step 4 (up, N): walk back N words from the tag
// Инструмент для ступени 4 (up, N): пройти назад на N слов от тега
package main

import (
	"fmt"
	"strings"
)

func main() {
	// The tag (up, 2) is cut into two words: "(up," and "2)"
	// Тег (up, 2) разрезан на два слова: "(up," и "2)"
	words := strings.Fields("it was a good day (up, 2)")

	// Where "(up," stands and how many words to change
	// Где стоит "(up," и сколько слов поменять
	i := 5
	n := 2

	// Back from the tag: step j = 1, 2, ... up to n
	// Назад от тега: шаг j = 1, 2, ... до n
	for j := 1; j <= n; j++ {
		fmt.Println(j, i-j, words[i-j])
	}

	// Same walk, but now change each word to capitals
	// Тот же проход, но теперь каждое слово — заглавными
	for j := 1; j <= n; j++ { // ← НОВОЕ
		words[i-j] = strings.ToUpper(words[i-j]) // ← НОВОЕ
	} // ← НОВОЕ
	fmt.Println(words) // ← НОВОЕ

	// Edge: "go (up, 2)" — i = 1, n = 2; on j = 2, i-j = -1, no such cell:
	// panic: runtime error: index out of range [-1]
	// Край: "go (up, 2)" — i = 1, n = 2; на j = 2 будет i-j = -1, такой ячейки нет:
	// panic: runtime error: index out of range [-1]
}
