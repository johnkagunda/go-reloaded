  package piscine

import "strconv"

func HandleHex(words []string) []string {
	for i := 0; i < len(words); i++ {
		if words[i] == "(hex)" && i > 0 {
			val, err := strconv.ParseInt(words[i-1], 16, 64)
			if err == nil {
				words[i-1] = strconv.FormatInt(val, 10)
			}
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return words
}
