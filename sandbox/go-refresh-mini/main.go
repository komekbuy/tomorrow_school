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

	// 5. Цикл по словам с номером: (up), (low), (cap)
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
		// 6.   там же (up, N)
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
		if w == "(low," {
			num := strings.TrimSuffix(words[i+1], ")")
			n, err := strconv.Atoi(num)
			if err != nil {
				fmt.Println("error", err)
				return
			}
			for j := 1; j <= n && i-j >= 0; j++ {
				words[i-j] = strings.ToLower(words[i-j])
			}
			words[i+1] = ""
		}
		if w == "(cap," {
			num := strings.TrimSuffix(words[i+1], ")")
			n, err := strconv.Atoi(num)
			if err != nil {
				fmt.Println("error", err)
				return
			}
			for j := 1; j <= n && i-j >= 0; j++ {
				prev := words[i-j]
				words[i-j] = strings.ToUpper(prev[:1]) + strings.ToLower(prev[1:])
			}
			words[i+1] = ""
		}
		// 7.   там же (hex), (bin)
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
		if w != "(up)" && w != "(low)" && w != "(cap)" && w != "(up," && w != "" && w != "(hex)" && w != "(bin)" && w != "(low," && w != "(cap," {
			result = append(result, w)
		}
	}
	// 9. Знаки → clean
	clean := []string{}
	for _, w := range result {
		rest := strings.TrimLeft(w, ";:,.?!")
		marks := strings.TrimSuffix(w, rest)

		if marks != "" && len(clean) > 0 {
			clean[len(clean)-1] = clean[len(clean)-1] + marks
			w = rest
		}
		if w != "" {
			clean = append(clean, w)
		}
	}
	// 10. Кавычки: пустой quoted и коробка open = false до цикла →
	quoted := []string{}
	open := false
	//     круг по clean с номером →
	for i, w := range clean {
		//     кавычка, коробка false, справа есть слово → приклеить к следующему спереди, коробка true, w стереть →
		if w == "'" && open == false && i+1 < len(clean) {
			clean[i+1] = "'" + clean[i+1]
			open = true
			w = ""
		}
		//     кавычка, коробка true, в quoted есть слово → приклеить к последнему сзади, коробка false, w стереть →
		if w == "'" && open == true && len(quoted) > 0 {
			quoted[len(quoted)-1] = quoted[len(quoted)-1] + "'"
			open = false
			w = ""
		}
		//     w не пустое → в quoted
		if w != "" {
			quoted = append(quoted, w)
		}
	}

	// иду по словам quoted по одному и помню номер
	for i, w := range quoted {
		//вижу a или A, и номер соседа меньше длины списка
		if strings.ToLower(w) == "a" && i+1 < len(quoted) {
			//беру следующее слово
			next := quoted[i+1]
			//беру его первую букву, маленькой
			first := strings.ToLower(next[:1])
			//если эта буква среди aeiouh
			if strings.Contains("aeiuoh", first) {
				//дописываю к слову n
				quoted[i] = w + "n"
			}
		}
	}

	// 11. Запись: склеить quoted через пробел → в файл; ошибка → сообщить и выйти
	text = strings.Join(quoted, " ")

	err = os.WriteFile(output, []byte(text), 0644)
	if err != nil {
		fmt.Println("error", err)
		return
	}
}
