// Tool for step 4 (up, N): turn the text "2" into the number 2
// Инструмент для ступени 4 (up, N): превратить текст "2" в число 2
package main

import (
	"fmt"
	"strconv"
	"strings" // ← НОВОЕ
)

func main() {
	// Text: + glues two texts together
	// Текст: + склеивает два текста
	s := "2"
	fmt.Println(s + s)

	// Number: strconv.Atoi turns text into a number
	// Число: strconv.Atoi превращает текст в число
	n, err := strconv.Atoi(s)
	if err != nil {
		fmt.Println("error", err)
		return
	}
	fmt.Println(n + n)

	// The tag (up, 2) has a space inside, so Fields cuts it into two words
	// В теге (up, 2) внутри пробел, поэтому Fields режет его на два слова
	words := strings.Fields("go home (up, 2)") // ← НОВОЕ
	fmt.Println(len(words), words[3])          // ← НОВОЕ

	// Cut the ")" off the end, then the text becomes a number
	// Отрезать ")" с конца — тогда текст превращается в число
	num := strings.TrimSuffix(words[3], ")") // ← НОВОЕ
	fmt.Println(num)                         // ← НОВОЕ
	count, err := strconv.Atoi(num)          // ← НОВОЕ
	if err != nil {                          // ← НОВОЕ
		fmt.Println("error", err) // ← НОВОЕ
		return                    // ← НОВОЕ
	} // ← НОВОЕ
	fmt.Println(count + count) // ← НОВОЕ
}
