package punct

import "strings"

func Spacing(result []string) []string {
	clean := []string{}
	for _, w := range result {
		rest := strings.TrimLeft(w, ".,:;!?")
		marks := strings.TrimSuffix(w, rest)
		if marks != "" && len(clean) > 0 {
			clean[len(clean)-1] = clean[len(clean)-1] + marks
			w = rest
		}
		if w != "" {
			clean = append(clean, w)
		}
	}
	return clean
}
