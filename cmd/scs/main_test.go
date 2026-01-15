package main

import (
	"testing"
)

func TestIsVowel(t *testing.T) {
	tests := []struct {
		char     rune
		expected bool
	}{
		{'a', true},
		{'e', true},
		{'i', true},
		{'o', true},
		{'u', true},
		{'A', true},
		{'E', true},
		{'b', false},
		{'c', false},
		{'z', false},
	}

	for _, tt := range tests {
		t.Run(string(tt.char), func(t *testing.T) {
			result := isVowel(tt.char)
			if result != tt.expected {
				t.Errorf("isVowel(%c) = %v, want %v", tt.char, result, tt.expected)
			}
		})
	}
}

func TestSortCharacters(t *testing.T) {
	tests := []struct {
		name               string
		input              string
		expectedVowels     string
		expectedConsonants string
	}{
		{
			name:               "Sample Case",
			input:              "Sample Case",
			expectedVowels:     "aeae",
			expectedConsonants: "smplcs",
		},
		{
			name:               "All Vowels",
			input:              "aeiou",
			expectedVowels:     "aeiou",
			expectedConsonants: "",
		},
		{
			name:               "All Consonants",
			input:              "bcdfg",
			expectedVowels:     "",
			expectedConsonants: "bcdfg",
		},
		{
			name:               "Mixed Case",
			input:              "HeLLo WoRLd",
			expectedVowels:     "eoo",
			expectedConsonants: "hllwrld",
		},
		{
			name:               "With Numbers and Special Chars",
			input:              "Test123!@#",
			expectedVowels:     "e",
			expectedConsonants: "tst",
		},
		{
			name:               "Empty String",
			input:              "",
			expectedVowels:     "",
			expectedConsonants: "",
		},
		{
			name:               "Only Spaces",
			input:              "     ",
			expectedVowels:     "",
			expectedConsonants: "",
		},
		{
			name:               "Single Vowel",
			input:              "a",
			expectedVowels:     "a",
			expectedConsonants: "",
		},
		{
			name:               "Single Consonant",
			input:              "b",
			expectedVowels:     "",
			expectedConsonants: "b",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vowels, consonants := sortCharacters(tt.input)

			if vowels != tt.expectedVowels {
				t.Errorf("vowels = %q, want %q", vowels, tt.expectedVowels)
			}

			if consonants != tt.expectedConsonants {
				t.Errorf("consonants = %q, want %q", consonants, tt.expectedConsonants)
			}
		})
	}
}

func TestSortCharactersPreservesOrder(t *testing.T) {
	input := "Programming"
	vowels, consonants := sortCharacters(input)

	// Expected order: vowels = "oai", consonants = "prgrmmng"
	expectedVowels := "oai"
	expectedConsonants := "prgrmmng"

	if vowels != expectedVowels {
		t.Errorf("Order not preserved in vowels: got %q, want %q", vowels, expectedVowels)
	}

	if consonants != expectedConsonants {
		t.Errorf("Order not preserved in consonants: got %q, want %q", consonants, expectedConsonants)
	}
}
