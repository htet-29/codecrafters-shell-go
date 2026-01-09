package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var builtinsCommand = map[string]bool{
	"echo": true,
	"exit": true,
	"type": true,
	"pwd":  true,
	"cd":   true,
}

func printExecutable(executable string) {
	if builtinsCommand[executable] {
		fmt.Printf("%s is a shell builtin\n", executable)
	} else if execPath, isExec := isExecutable(executable); isExec {
		fmt.Printf("%s is %s\n", executable, execPath)
	} else {
		fmt.Printf("%s: not found\n", executable)
	}
}

func executeCommand(name string, args ...string) {
	cmd := exec.Command(name, args...)
	out, err := cmd.Output()
	if err != nil {
		fmt.Println(args)
		fmt.Fprintf(os.Stderr, "failed to execute command!: %v\n", err)
		return
	}
	fmt.Print(string(out))
}

func isExecutable(cmd string) (string, bool) {
	cmd, _, _ = strings.Cut(cmd, " ")
	execPath, err := exec.LookPath(cmd)
	if err != nil {
		return "", false
	}
	return execPath, true
}

func printWorkingDirectory() {
	dir, _ := os.Getwd()
	fmt.Println(dir)
}

func changeDirectory(dir string) {
	if dir == "~" {
		home := os.Getenv("HOME")
		err := os.Chdir(home)
		if err != nil {
			fmt.Printf("cd: %s: No such file or directory\n", dir)
		}
		return
	}

	err := os.Chdir(dir)
	if err != nil {
		fmt.Printf("cd: %s: No such file or directory\n", dir)
	}
}

func parseInput(input string) []string {
	var args []string
	var currentArg []rune
	isEscaped := false
	hasContent := false // track if we've started a word (even an empty quoted one)

	runes := []rune(input)
	var quoteMode rune // tract " or '

	for i := range len(runes) {
		char := runes[i]

		if char == '\\' && quoteMode == 0 {
			isEscaped = true
			continue
		}

		// if not in quote mode, start quote mode
		if quoteMode == 0 && !isEscaped {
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
			isEscaped = false
			continue
		}

		// Outside quotes and found whitespace
		if quoteMode == 0 && (char == ' ' || char == '\t') {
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
			isEscaped = false
		}

	}

	// Add the final word if the line didn't end in a space
	if hasContent || len(currentArg) > 0 {
		args = append(args, string(currentArg))
	}

	return args
}
