package main

import (
	"fmt"
	"go-refresh-mini/internal/cases"
	"go-refresh-mini/internal/grammar"
	"go-refresh-mini/internal/numbers"
	"go-refresh-mini/internal/punct"
	"go-refresh-mini/internal/quotes"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("error: <in> <out>")
		return
	}

	input := os.Args[1]
	output := os.Args[2]

	data, err := os.ReadFile(input)
	if err != nil {
		fmt.Println("error", err)
		return
	}

	text := string(data)
	words := strings.Fields(text)

	words, err = cases.Transform(words)
	if err != nil {
		fmt.Println("error", err)
		return
	}
	words, err = numbers.Convert(words)
	if err != nil {
		fmt.Println("error", err)
		return
	}

	result := []string{}
	for _, w := range words {
		if w != "(up)" && w != "(low)" && w != "(cap)" && w != "(up," && w != "(low," && w != "(cap," && w != "" && w != "(hex)" && w != "(bin)" {
			result = append(result, w)
		}
	}

	clean := punct.Spacing(result)

	quoted := quotes.Single(clean)

	quoted = grammar.Articles(quoted)

	text = strings.Join(quoted, " ")

	err = os.WriteFile(output, []byte(text), 0644)
	if err != nil {
		fmt.Println("error", err)
		return
	}
}
