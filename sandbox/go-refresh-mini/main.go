package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// 1. Проверка: в команде не три слова → подсказка и выход
	if len(os.Args) != 3 {
		fmt.Println("error: <in> <out>")
		return
	}

	// 2. Имена: входной и выходной файл
	input := os.Args[1]
	output := os.Args[2]

	// 3. Чтение входного файла, ошибка → печать и выход
	data, err := os.ReadFile(input)
	if err != nil {
		fmt.Println("error", err)
		return
	}

	// 4. Байты в текст
	text := string(data)
	// 5. Слова: порезать текст по пробелам
	words := strings.Fields(text)

	// 6. Теги, один цикл: (up), (low), (cap), (up, N), (hex), (bin)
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
		if w == "(up," {
			num := strings.TrimSuffix(words[i+1], ")")
			n, err := strconv.Atoi(num)
			if err != nil {
				fmt.Println("error", err)
				return
			}
			for j := 1; j <= n && i-j >= 0; j++ { 
				words[i-j] = strings.ToUpper(words[i-j])
			}
			words[i+1] = ""
		}
		if w == "(hex)" {
			n, err := strconv.ParseInt(words[i-1], 16, 64) // подсмотрел
			if err != nil {
				fmt.Println("error", err)
				return
			}
			words[i-1] = strconv.FormatInt(n, 10)
		}
		if w == "(bin)" {
			n, err := strconv.ParseInt(words[i-1], 2, 64)
			if err != nil {
				fmt.Println("error", err)
				return
			}
			words[i-1] = strconv.FormatInt(n, 10)
		}
	}
	// 7. Без тегов: в result всё, кроме тегов и пустых ячеек
	result := []string{}
	for _, w := range words { // подсмотрел забыл про создать цикл сразу с условия начал
		if w != "(up)" && w != "(low)" && w != "(cap)" && w != "(up," && w != "" && w != "(hex)" && w != "(bin)" {
			result = append(result, w)
		}
	}
	// 8. Склейка в текст
	text = strings.Join(result, " ")
	// 9. Запись в выходной файл
	err = os.WriteFile(output, []byte(text), 0644)
	if err != nil {
		fmt.Println("error", err)
		return
	}
}
