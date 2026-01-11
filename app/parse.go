package main

import (
	"slices"
)

func parseInput(input string) []string {
	var args []string
	var currentArg []rune
	isEscaped := false
	hasContent := false // track if we've started a word (even an empty quoted one)

	runes := []rune(input)
	var quoteMode rune // tract " or '

	escapedChars := []rune{
		'"', '\\',
	}

	for i := range len(runes) {
		char := runes[i]

		if isEscaped {
			// if in quote and found no escaped characters
			if quoteMode == '"' && !slices.Contains(escapedChars, char) {
				currentArg = append(currentArg, '\\', char)
			} else {
				currentArg = append(currentArg, char)
			}
			hasContent = true
			isEscaped = false
			continue
		}

		if char == '\\' && quoteMode != '\'' {
			isEscaped = true
			continue
		}

		// if not in quote mode, start quote mode
		if quoteMode == 0 {
			if char == '"' || char == '\'' {
				quoteMode = char
				hasContent = true
				continue
			}
		} else {
			// condition for closing the quote
			if char == quoteMode {
				quoteMode = 0 // close quote mode
				continue
			}

			// Inside quotes: take everthin litterally
			currentArg = append(currentArg, char)
			continue
		}

		// Outside quotes and found whitespace
		if char == ' ' || char == '\t' {
			// if we have content, finish the current word
			if hasContent || len(currentArg) > 0 {
				args = append(args, string(currentArg))
				currentArg = []rune{}
				hasContent = false
			}
		} else {
			// Normal character
			currentArg = append(currentArg, char)
			hasContent = true
		}

	}

	// Add the final word if the line didn't end in a space
	if hasContent || len(currentArg) > 0 {
		args = append(args, string(currentArg))
	}

	return args
}
