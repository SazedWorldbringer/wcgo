package wc

import "unicode"

func CountBytes(data []byte) int {
	count := len(data)
	return count
}

func CountLines(data []byte) int {
	count := 0

	for _, b := range data {
		if b == '\n' {
			count++
		}
	}

	return count
}

func CountWords(data []byte) int {
	wordCount := 0
	inWord := false

	for _, r := range string(data) {
		if unicode.IsSpace(r) {
			inWord = false
		} else if !inWord {
			inWord = true
			wordCount++
		}
	}

	return wordCount
}
