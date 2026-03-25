package tree

import (
	"strconv"
	"strings"
)

func Capitalize(input string) string {
	if len(input) == 0 {
		return input
	}
	input = strings.ToLower(input)

	firstChar := rune(input[0])
	if firstChar >= 'a' && firstChar <= 'z' {
		firstChar = firstChar - 32
	}
	return string(firstChar) + input[1:]
}

func CaseSensitive(text string) string {

	words := strings.Fields(text)

	for i := 1; i < len(words); i++ {

		toCase := words[i-1]

		if words[i] == "(up)" {
			words[i-1] = strings.ToUpper(toCase)
			words = append(words[:i], words[i+1:]...)
			i--
			continue
		}

		if words[i] == "(low)" {
			words[i-1] = strings.ToLower(toCase)
			words = append(words[:i], words[i+1:]...)
			i--
			continue
		}

		if words[i] == "(cap)" {

			words[i-1] = Capitalize(toCase)
			words = append(words[:i], words[i+1:]...)
			i--
			continue
		}

		// Handle (up, n) (low, n) (cap, n)
		var convertFunc func(string) string

		switch words[i] {
		case "(up,":
			convertFunc = strings.ToUpper
		case "(low,":
			convertFunc = strings.ToLower
		case "(cap,":
			convertFunc = Capitalize
		}

		if convertFunc != nil && i+1 < len(words) {

			numStr := strings.TrimSuffix(words[i+1], ")")
			num, err := strconv.Atoi(numStr)

			if err == nil {
				for j := 0; j < num && i-1-j >= 0; j++ {
					words[i-1-j] = convertFunc(words[i-1-j])
				}

				words = append(words[:i], words[i+2:]...)
				i--
			}
		}
	}

	return strings.Join(words, " ")
}
