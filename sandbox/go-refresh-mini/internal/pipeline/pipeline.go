package pipeline

import (
	"fmt"
	"go-refresh-mini/internal/ai"
	"go-refresh-mini/internal/cases"
	"go-refresh-mini/internal/grammar"
	"go-refresh-mini/internal/numbers"
	"go-refresh-mini/internal/punct"
	"go-refresh-mini/internal/quotes"
	"os"
	"strings"
)

// данная функция беред входящий текст и проходит по всем функциям как конвейер(pipeline)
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

// эту функцию вызывает main: проверяет, что даны два файла, читает входной файл, отдаёт текст в Process, пишет результат в выходной файл, а с --lang ещё печатает язык
func Run(args []string) {
	// Two files are required, flags may follow them.
	// Два файла обязательны, после них могут идти флаги.
	if len(args) < 3 {
		fmt.Println("error: <in> <out> [--lang]")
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

	// Flags after the two files: --lang prints the language of the processed text.
	// Флаги после двух файлов: --lang печатает язык обработанного текста.
	for _, flag := range args[3:] {
		if flag == "--lang" {
			fmt.Println(ai.Detect(text))
		}
	}
}
