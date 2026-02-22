package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

var BuiltIns = make(map[string]func([]string))

func main() {
	buf := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("$ ")
		cmd, args, err := readCommand(buf)

		switch {
		case errors.Is(err, io.EOF):
			return
		case err != nil:
			fmt.Printf("error reading command: %v\n", err)
			continue
		case cmd == "":
			continue
		}

		fn, found := BuiltIns[cmd]

		if found {
			fn(args)
		}
		// input, err := bufio.NewReader(os.Stdin).ReadString('\n')
		// if err != nil {
		// 	panic(err)
		// }
		//
		// input = strings.TrimSuffix(input, "\n")
		// args := parseInput(input)
		//
		// command := args[0]
		// para := args[1:]
		//
		// if command == "exit" {
		// 	break
		// } else if command == "type" {
		// 	if len(para) > 1 {
		// 		fmt.Println("type: accept only one argument.")
		// 		continue
		// 	}
		// 	printExecutable(para[0])
		// } else if command == "pwd" {
		// 	printWorkingDirectory()
		// } else if command == "cd" {
		// 	changeDirectory(para[0])
		// } else if _, isExec := isExecutable(command); isExec {
		// 	executeCommand(command, para...)
		// } else {
		// 	fmt.Printf("%s: command not found\n", command)
		// }
	}
}
