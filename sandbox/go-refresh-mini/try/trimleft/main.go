// Tools for step 6 (punctuation marks): cut the marks off the start of a word, find the last cell of a list
// Инструменты для ступени 6 (знаки): отрезать знаки от начала слова, найти последнюю ячейку списка
package main

import (
	"fmt"
	"strings"
)

func main() {
	// TrimLeft cuts off the start every character from the set, until it meets another one
	// TrimLeft отрезает от начала все символы из набора, пока не встретит другой
	w := ",and"
	rest := strings.TrimLeft(w, ".,!?:;")
	fmt.Println(rest)

	// TrimSuffix cuts the rest off the end: what is left is the marks themselves
	// TrimSuffix отрезает остаток с конца: остаются сами знаки
	marks := strings.TrimSuffix(w, rest)
	fmt.Println(marks)

	// A word made only of marks: nothing is left of it
	// Слово только из знаков: от него ничего не остаётся
	w = "!!"
	rest = strings.TrimLeft(w, ".,!?:;")
	marks = strings.TrimSuffix(w, rest)
	fmt.Println(len(rest), marks)

	// The last cell of a list: its number is len - 1
	// Последняя ячейка списка: её номер — len - 1
	clean := []string{"over", "there"}
	fmt.Println(len(clean)-1, clean[len(clean)-1])

	// Glue the marks to the last word
	// Приклеить знаки к последнему слову
	clean[len(clean)-1] = clean[len(clean)-1] + ","
	fmt.Println(clean)
}
