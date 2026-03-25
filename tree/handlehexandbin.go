package tree

import (
	"strconv"
	"strings"
)

func ToDecimal(newWord string, base int) (int64, error) {
	return strconv.ParseInt(newWord, base, 64)
}

func HandleHexAndBin(t string) string {
	words := strings.Fields(t)
	for i := 1; i < len(words); i++ {
		if words[i] == "(hex)" || words[i] == "(bin)" {
			newWord := words[i-1]

			base := 2
			if words[i] == "(hex)" {
				base = 16
			}
			decimal, err := strconv.ParseInt(newWord, base, 64)
			if err == nil {
				words[i-1] = strconv.FormatInt(decimal, 10)
			}
			words = append(words[:i], words[i+1:]...)
			i-- // Adjust index after removing the element
		}
	}
	return strings.Join(words, " ")
}
