package quotes

import "strings"

// эта функция прилипает открытые ковычки в начало слова и закрытые в конец слова
func Single(clean []string) []string {
	quoted := []string{}
	open := false
	for i, w := range clean {
		if w == "'" && open == false && i+1 < len(clean) {
			clean[i+1] = "'" + clean[i+1]
			open = true
			w = ""
		}
		// The closing quote may already carry marks: "'," or "'.".
		// К закрывающей кавычке уже могли прилипнуть знаки: "'," или "'.".
		if strings.HasPrefix(w, "'") && strings.Trim(w, "'.,:;!?") == "" && open == true && len(quoted) > 0 {
			quoted[len(quoted)-1] = quoted[len(quoted)-1] + w
			open = false
			w = ""
		}
		if w != "" {
			quoted = append(quoted, w)
		}
	}
	return quoted
}
