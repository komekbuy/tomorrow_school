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

	result := []string{}
	for _, w := range words {
		if w != "(up)" && w != "(low)" && w != "(cap)" && w != "(up," && w != "(low," && w != "(cap," && w != "" && w != "(hex)" && w != "(bin)" {
			result = append(result, w)
		}
	}

	clean := []string{}
	for _, w := range result {
		rest := strings.TrimLeft(w, ":;,.!?")
		marks := strings.TrimSuffix(w, rest)
		if marks != "" && len(clean) > 0 {
			clean[len(clean)-1] = clean[len(clean)-1] + marks
			w = rest
		}
		if w != "" {
			clean = append(clean, w)
		}
	}

	quoted := []string{}
	open := false
	for i, w := range clean {
		if w == "'" && open == false && i+1 < len(clean) {
			clean[i+1] = "'" + clean[i+1]
			open = true
			w = ""
		}
		if w == "'" && open == true && len(quoted) > 0 {
			quoted[len(quoted)-1] = quoted[len(quoted)-1] + "'"
			open = false
			w = ""
		}
		if w != "" {
			quoted = append(quoted, w)
		}
	}

	for i, w := range quoted {
		if strings.ToLower(w) == "a" && i+1 < len(quoted) {
			next := quoted[i+1]
			first := strings.Contains("aeuioh", strings.ToLower(next[:1]))
			if first {
				quoted[i] = w + "n"
			}
		}
	}

	text = strings.Join(quoted, " ")

	err = os.WriteFile(output, []byte(text), 0644)
	if err != nil {
		fmt.Println("error", err)
		return
	}
}
