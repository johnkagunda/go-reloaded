package piscine

import (
	"strconv"
	"strings"
)

func applyCase(word, mode string) string {
	switch mode {
	case "up":
		return strings.ToUpper(word)
	case "low":
		return strings.ToLower(word)
	case "cap":
		if len(word) == 0 {
			return word
		}
		return strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
	}
	return word
}

func HandleCase(words []string) []string {
	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(") && strings.HasSuffix(words[i], ")") {
			tag := strings.Trim(words[i], "()")
			parts := strings.Split(tag, ",")
			mode := parts[0]
			count := 1

			if len(parts) == 2 {
				count, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
			}

			for j := 1; j <= count && i-j >= 0; j++ {
				words[i-j] = applyCase(words[i-j], mode)
			}

			words = append(words[:i], words[i+1:]...)
			i--
		}
	}
	return words
}
