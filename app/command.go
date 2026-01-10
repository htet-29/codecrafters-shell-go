//nolint:unused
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
