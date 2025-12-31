package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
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
		} else if commands := strings.Split(command, " "); len(commands) > 1 {
			out, err := exec.Command(commands[0], commands[1:]...).Output()
			if err != nil {
				echoMsg("Invalid Command!")
			}
			fmt.Print(string(out))
		} else {
			printCommandNotFound(command)
		}
	}
}
