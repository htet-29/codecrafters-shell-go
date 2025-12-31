package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var builtinsCommand = map[string]bool{
	"echo": true,
	"exit": true,
	"type": true,
}

func main() {
	for {
		fmt.Print("$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			panic(err)
		}
		command = strings.TrimSpace(command)
		if command == "exit" {
			break
		} else if command, found := strings.CutPrefix(command, "type "); found {
			handleTypeCommand(command)
		} else if msg, found := strings.CutPrefix(command, "echo "); found {
			echoMsg(msg)
		} else {
			printCommandNotFound(command)
		}
	}
}
