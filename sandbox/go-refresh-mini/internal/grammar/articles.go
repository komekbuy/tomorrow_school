package grammar

import "strings"

// иправляет артикл, если слово начинается на гласные буквы или 'h' и если перед нимстоит артикль 'a' то к 'a' прибавляется 'n' и становиться 'an'
func Articles(quoted []string) []string {
	for i, w := range quoted {
		if strings.ToLower(w) == "a" && i+1 < len(quoted) {
			next := quoted[i+1]
			first := strings.Contains("aieouh", strings.ToLower(next[:1]))
			if first {
				quoted[i] = w + "n"
			}
		}
	}
	return quoted
}
