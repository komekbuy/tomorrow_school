package grammar

import "strings"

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
