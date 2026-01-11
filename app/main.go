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

		input = strings.TrimSuffix(input, "\n")
		args := parseInput(input)

		command := args[0]
		para := args[1:]

		if command == "exit" {
			break
		} else if command == "type" {
			if len(para) > 1 {
				fmt.Println("type: accept only one argument.")
				continue
			}
			printExecutable(para[0])
		} else if command == "pwd" {
			printWorkingDirectory()
		} else if command == "cd" {
			changeDirectory(para[0])
		} else if _, isExec := isExecutable(command); isExec {
			executeCommand(command, para...)
		} else {
			fmt.Printf("%s: command not found\n", command)
		}
	}
}
