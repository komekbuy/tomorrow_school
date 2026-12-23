package quotes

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
		if w == "'" && open == true && len(quoted) > 0 {
			quoted[len(quoted)-1] = quoted[len(quoted)-1] + "'"
			open = false
			w = ""
		}
		if w != "" {
			quoted = append(quoted, w)
		}
	}
	return quoted
}
