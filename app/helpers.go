package main

import "fmt"

func printBuiltinCommand(command string) {
	fmt.Printf("%s is a shell builtin\n", command)
}

func printCommandNotFound(command string) {
	fmt.Printf("%s: command not found\n", command)
}

func printBuiltinCommandNotFound(command string) {
	fmt.Printf("%s: not found\n", command)
}

func echoMsg(msg string) {
	fmt.Println(msg)
}
