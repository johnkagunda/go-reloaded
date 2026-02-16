package main

import (
	"os"
	"strings"
   "go-reloaded/piscine/unit_test"
	"go-reloaded/piscine"
)

func main() {
	if len(os.Args) != 3 {
		return
	}

	input, err := piscine.ReadFile(os.Args[1])
	if err != nil {
		return
	}

	words := strings.Fields(input)

	words = piscine.HandleHex(words)
	words = piscine.HandleBin(words)
	words = piscine.HandleCase(words)
	words = piscine.HandleArticles(words)

	result := strings.Join(words, " ")
	result = piscine.HandlePunctuation(result)
	result = piscine.HandleQuotes(result)

	piscine.WriteFile(os.Args[2], result)
}
