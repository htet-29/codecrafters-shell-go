package main

func parseInput(input string) []string {
	var args []string
	var currentArg []rune
	isEscaped := false
	hasContent := false // track if we've started a word (even an empty quoted one)

	runes := []rune(input)
	var quoteMode rune // tract " or '

	for i := range len(runes) {
		char := runes[i]

		if isEscaped {
			currentArg = append(currentArg, char)
			hasContent = true
			isEscaped = false
			continue
		}

		if char == '\\' && quoteMode == 0 {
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
