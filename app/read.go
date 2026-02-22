package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

func readCommand(buf *bufio.Reader) (cmd string, args []string, err error) {
	parts, err := readQuoteLine(buf)
	if err != nil {
		return "", nil, err
	}

	if len(parts) == 0 {
		return "", nil, nil
	}

	return parts[0], parts[1:], nil
}

func readQuoteLine(r *bufio.Reader) ([]string, error) {
	parts := make([]string, 0)
	currentPart := strings.Builder{}
	inSingleQuote := false
	inDoubleQuote := false
	inBlackslash := false

	appendPart := func() {
		if currentPart.Len() > 0 {
			parts = append(parts, currentPart.String())
			currentPart.Reset()
		}
	}

readline:
	for {
		ch, _, err := r.ReadRune()

		if errors.Is(err, io.EOF) {
			break readline
		}

		if err != nil {
			return nil, fmt.Errorf("error reading command: %w", err)
		}

		if inBlackslash {
			currentPart.WriteRune(ch)
			inBlackslash = false
			continue
		}

		switch ch {
		case ' ':
			if !inSingleQuote && !inDoubleQuote {
				appendPart()
			} else {
				currentPart.WriteRune(ch)
			}
		case '\'':
			if !inDoubleQuote {
				inSingleQuote = !inSingleQuote
			} else {
				currentPart.WriteRune(ch)
			}
		case '"':
			if !inSingleQuote {
				inDoubleQuote = !inDoubleQuote
			} else {
				currentPart.WriteRune(ch)
			}
		case '\\':
			if !inSingleQuote {
				inBlackslash = !inBlackslash
			} else {
				currentPart.WriteRune(ch)
			}
		case '\r':
			if inSingleQuote && inDoubleQuote {
				currentPart.WriteRune(ch)
			}
		case '\n':
			if !inSingleQuote && !inDoubleQuote {
				break readline
			} else {
				currentPart.WriteRune(ch)
			}
		default:
			currentPart.WriteRune(ch)
		}
	}

	appendPart()
	return parts, nil
}
