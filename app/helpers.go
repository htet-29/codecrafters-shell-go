package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func printBuiltinCommand(command string) {
	fmt.Printf("%s is a shell builtin\n", command)
}

func printCommandNotFound(command string) {
	fmt.Printf("%s: command not found\n", command)
}

func echoMsg(msg string) {
	fmt.Println(msg)
}

func locateExecutableAndPrint(command string) {
	pathEnv := os.Getenv("PATH")
	paths := filepath.SplitList(pathEnv)
	for _, path := range paths {
		exec := path + "/" + command
		if isExecutable(exec) {
			echoMsg(fmt.Sprintf("%s is %s", command, path))
			return
		}
	}
	echoMsg(fmt.Sprintf("%s: not found", command))
}

func isExecutable(path string) bool {

	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	return info.Mode().IsRegular() && (info.Mode()&0111 != 0)
}
