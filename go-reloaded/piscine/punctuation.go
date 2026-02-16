package piscine

import "regexp"

func HandlePunctuation(text string) string {
	reBefore := regexp.MustCompile(`\s+([.,!?;:])`)
	text = reBefore.ReplaceAllString(text, "$1")

	reAfter := regexp.MustCompile(`([.,!?;:])([A-Za-z])`)
	text = reAfter.ReplaceAllString(text, "$1 $2")

	return text
}
