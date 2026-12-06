// Tool for step 5 (hex), (bin): turn hex or binary text into a normal number
// Инструмент для ступени 5 (hex), (bin): шестнадцатеричный или двоичный текст — в обычное число
package main

import (
	"fmt"
	"strconv"
)

func main() {
	// Hex text to a number: base 16
	// Шестнадцатеричный текст в число: основание 16
	n, err := strconv.ParseInt("1E", 16, 64)
	if err != nil {
		fmt.Println("error", err)
		return
	}
	fmt.Println(n + 1)

	// Binary text to a number: base 2
	// Двоичный текст в число: основание 2
	b, err := strconv.ParseInt("10", 2, 64)
	if err != nil {
		fmt.Println("error", err)
		return
	}
	fmt.Println(b + 1)

	// Number back to text, to put it into the list of words
	// Число обратно в текст, чтобы положить его в список слов
	word := strconv.FormatInt(n, 10)
	fmt.Println(word + "!")
}
