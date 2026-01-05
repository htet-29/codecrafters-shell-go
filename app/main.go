package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	for {
		fmt.Print("$ ")
		input, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			panic(err)
		}

		input = strings.TrimSpace(input)
		if input == "exit" {
			break
		} else if name, found := strings.CutPrefix(input, "type "); found {
			printExecutable(name)
		} else if input == "pwd" {
			printWorkingDirectory()
		} else if dir, found := strings.CutPrefix(input, "cd "); found {
			changinDirectory(dir)
		} else if _, isExec := isExecutable(input); isExec {
			args := strings.Split(input, " ")
			executeCommand(args[0], args[1:]...)
		} else {
			fmt.Printf("%s: command not found\n", input)
		}
	}
}
