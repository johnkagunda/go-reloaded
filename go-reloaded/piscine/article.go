package piscine

import "strings"

func HandleArticles(words []string) []string {
	vowels := "aeiouh"

	for i := 0; i < len(words)-1; i++ {
		if strings.ToLower(words[i]) == "a" {
			next := strings.ToLower(words[i+1])
			if len(next) > 0 && strings.ContainsRune(vowels, rune(next[0])) {
				if words[i] == "A" {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		}
	}
	return words
}
