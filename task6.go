package main

import (
	"fmt"
	"strings"
	"unicode"
)

func task6() {
	sentence := "Садок вишневий коло хати"

	fmt.Printf("Початковий рядок:\n\"%s\"\n\n", sentence)

	foundWords := findWordsWithRepeatedFirstLetter(sentence)

	if len(foundWords) > 0 {
		fmt.Printf("Знайдені слова, де перша літера повторюється:\n%v\n", foundWords)
	} else {
		fmt.Println("Слів, що задовольняють умову, не знайдено.")
	}
}

// findWordsWithRepeatedFirstLetter знаходить слова, в яких перша літера входить до слова ще раз, ігноруючи регістр.
func findWordsWithRepeatedFirstLetter(text string) []string {
	splitter := func(c rune) bool {
		return unicode.IsSpace(c) || unicode.IsPunct(c)
	}
	words := strings.FieldsFunc(text, splitter)

	var result []string

	for _, originalWord := range words {
		lowerWord := strings.ToLower(originalWord)
		runes := []rune(lowerWord)

		if len(runes) <= 1 {
			continue
		}

		firstLetter := runes[0]
		restOfTheWord := string(runes[1:])

		if strings.ContainsRune(restOfTheWord, firstLetter) {
			result = append(result, originalWord)
		}
	}

	return result
}
