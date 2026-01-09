package main

import (
	"fmt"
	"strings"
)

func encryptWord(word string) string {
	if len(word) <= 1 {
		return word
	}

	first := word[0]

	rest := word[1:]
	runes := []rune(rest)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(first) + string(runes)
}

func encryptPhrase(phrase string) string {
	words := strings.Fields(phrase)

	for i, word := range words {
		words[i] = encryptWord(word)
	}

	return strings.Join(words, " ")
}

func main() {
	phrases := []string{
		"Pepe Schnele is a legend",
		"Brainrot memes are wild",
		"Normalno, esche posidim",
	}

	for _, phrase := range phrases {
		fmt.Println("Исходная фраза:   ", phrase)
		fmt.Println("Зашифрованная:   ", encryptPhrase(phrase))
		fmt.Println()
	}
}
