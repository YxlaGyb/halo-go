package router

import (
	"strings"
)

func stripHTMLTags(html string) string {
	var result strings.Builder
	inTag := false
	for _, r := range html {
		switch r {
		case '<':
			inTag = true
		case '>':
			inTag = false
		default:
			if !inTag {
				result.WriteRune(r)
			}
		}
	}
	return result.String()
}

func countWords(text string) int {
	count := 0
	inWord := false
	for _, r := range text {
		if r >= 0x4e00 && r <= 0x9fff {
			count++
			inWord = false
		} else if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			if !inWord {
				count++
				inWord = true
			}
		} else if r >= '0' && r <= '9' {
			if !inWord {
				count++
				inWord = true
			}
		} else {
			inWord = false
		}
	}
	return count
}

func calculateWordCountAndReadTime(content string) (wordCount int, readTime int) {
	plainText := stripHTMLTags(content)
	wordCount = countWords(plainText)
	readTime = wordCount/300 + 1
	if readTime < 1 {
		readTime = 1
	}
	return wordCount, readTime
}
