package main

import (
	"fmt"
	"os"
	"strconv"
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
			num := strings.TrimSuffix(words[i+1], ")") // подсмотрел
			n, err := strconv.Atoi(num)
				if err != nil {
					fmt.Println("error", err)
					return
				} // подсмотрел

			for j := 1; j <= n && i-j >= 0; j++ { // подсмотрел
				words[i-j] = strings.ToUpper(words[i-j]) 
			}
	
			words[i+1] = ""
		} // подсмотрел
	} // подсмотрел
	
	result := []string{}
	for _, w := range words {
		if w != "(up)" && w != "(low)" && w != "(cap)" && w != "(up," && w != "" {
			result = append(result, w)
		}
	}

	text = strings.Join(result, " ")

	err = os.WriteFile(output, []byte(text), 0644)
	if err != nil {
		fmt.Println("error", err)
		return
	}
}
