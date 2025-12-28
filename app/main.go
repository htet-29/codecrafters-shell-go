package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

var builtinsCommand = []string{
	"echo",
	"exit",
	"type",
}

func main() {
	for {
		fmt.Print("$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			panic(err)
		}
		command = strings.TrimSuffix(command, "\n")
		if command, found := strings.CutPrefix(command, "type "); found {
			if slices.Contains(builtinsCommand, command) {
				printBuiltinCommand(command)
			} else {
				printBuiltinCommandNotFound(command)
			}
		} else if command == "exit" {
			break
		} else if msg, found := strings.CutPrefix(command, "echo "); found {
			echoMsg(msg)
		} else {
			printCommandNotFound(command)
		}
	}
}
