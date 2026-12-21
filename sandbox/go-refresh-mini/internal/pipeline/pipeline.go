package pipeline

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

func Process(text string) (string, error) {
	words := strings.Fields(text)

	words, err := cases.Transform(words)
	if err != nil {
		return "", err
	}
	words, err = numbers.Convert(words)
	if err != nil {
		return "", err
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

	return text, nil
}

func Run(args []string) {
	if len(args) != 3 {
		fmt.Println("error: <in> <out>")
		return
	}

	input := args[1]
	output := args[2]

	data, err := os.ReadFile(input)
	if err != nil {
		fmt.Println("error", err)
		return
	}

	text := string(data)

	text, err = Process(text)
	if err != nil {
		fmt.Println("error", err)
		return
	}

	err = os.WriteFile(output, []byte(text), 0644)
	if err != nil {
		fmt.Println("error", err)
		return
	}
}
