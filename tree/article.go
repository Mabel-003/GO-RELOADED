package tree

import "strings"

func Article(vowel string) string {
	words := strings.Fields(vowel)

	isVowel := "aeiouAEIOU"

	for i := 0; i < len(words)-1; i++ {
		if words[i] == "a" || words[i] == "A" {
			if len(words[i+1]) > 0 && strings.ContainsRune(isVowel, rune(words[i+1][0])) {
				words[i] = "an"
			}
		}
	}
	return strings.Join(words, " ")
}
