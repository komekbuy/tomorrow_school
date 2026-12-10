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

	// 2. Имена файлов: вход и выход из команды
	input := os.Args[1]
	output := os.Args[2]

	// 3. Чтение файла: ошибка → сообщить и выйти
	data, err := os.ReadFile(input)
	if err != nil {
		fmt.Println("error", err)
		return
	}

	// 4. Слова: текст из байтов → разрезать по пробелам
	text := string(data)
	words := strings.Fields(text)

	// 5. Цикл по словам с номером: (up), (low), (cap) — слово перед тегом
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
		// 6.   там же (up, N): число из следующего слова → N слов назад заглавными → число стереть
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
		// 7.   там же (hex), (bin): слово перед тегом → в десятичное
		if w == "(hex)" {
			n, err := strconv.ParseInt(words[i-1], 16, 64)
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
	// 8. Фильтр: убрать теги и пустые → result
	result := []string{}
	for _, w := range words {
		if w != "(up)" && w != "(low)" && w != "(cap)" && w != "(up," && w != "" && w != "(bin)" && w != "(hex)" {
			result = append(result, w)
		}
	}
	// 9. Знаки: пустой clean до цикла → остаток и знаки → есть знаки и clean не пустой → приклеить к последнему, w = остаток → w не пустое → в clean
	clean := []string{}
	for _, w := range result {
		rest := strings.TrimLeft(w, "!?.,:;") // подсмотрел вместо strings написал strconv
		marks := strings.TrimSuffix(w, rest)
		if marks != "" && len(clean) > 0 { // подсмотрел
			clean[len(clean)-1] = clean[len(clean)-1] + marks // подсмотрел
			w = rest                                          // подсмотрел
		}
		if w != "" { // подсмотрел
			clean = append(clean, w) // подсмотрел
		}
	}
	text = strings.Join(clean, " ") // подсмотрел тут думал почему то что будет стоять изначальный вариант result
	// 10. Запись: склеить clean через пробел → в файл; ошибка → сообщить и выйти
	err = os.WriteFile(output, []byte(text), 0644)
	if err != nil {
		fmt.Println("error", err)
		return
	}
}
