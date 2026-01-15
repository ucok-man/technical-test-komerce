package main

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/ucok-man/test-komerce/internal/prompt"
)

func isVowel(c rune) bool {
	vowels := "aeiouAEIOU"
	return strings.ContainsRune(vowels, c)
}

func sortCharacters(s string) (string, string) {
	var vowels, consonants strings.Builder

	for _, char := range s {
		// Skip whitespaces
		if unicode.IsSpace(char) {
			continue
		}

		// Convert to lowercase
		lowerChar := unicode.ToLower(char)

		// Check if it's a letter
		if unicode.IsLetter(lowerChar) {
			if isVowel(lowerChar) {
				vowels.WriteRune(lowerChar)
			} else {
				consonants.WriteRune(lowerChar)
			}
		}
	}

	return vowels.String(), consonants.String()
}

func main() {
	input := prompt.Ask("Input one line of words: ")

	vowels, consonants := sortCharacters(input)

	fmt.Printf("Vowel Characters: %s\n", vowels)
	fmt.Printf("Consonant Characters: %s\n", consonants)
}
