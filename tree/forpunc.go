package tree

import "strings"

func ForPunc(words string) string {
	var result strings.Builder
	insideQuote := false

	for i := 0; i < len(words); i++ {
		if words[i] == '\'' {
			insideQuote = !insideQuote
		}
		if words[i] == ' ' && insideQuote {
			continue
		}
		if words[i] == ' ' && !insideQuote && i+1 < len(words) && strings.ContainsRune(".,!?:;", rune(words[i+1])) {
			continue
		}
		result.WriteByte(words[i])
		if !insideQuote && strings.ContainsRune(".,!?:;", rune(words[i])) && i+1 < len(words) && !strings.ContainsRune(".,!?:; ", rune(words[i+1])) {
			result.WriteByte(' ')
		}
	}
	return result.String()
}
