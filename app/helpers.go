package main

import (
	"fmt"
	"os/exec"
)

func handleTypeCommand(command string) {
	if builtinsCommand[command] {
		printBuiltinCommand(command)
	} else if execPath, err := exec.LookPath(command); err == nil {
		echoMsg(fmt.Sprintf("%s is %s", command, execPath))
	} else {
		echoMsg(fmt.Sprintf("%s: not found", command))
	}
}

// func findExecutables(command string) error {
// 	execPath, err := exec.LookPath(command)
// 	if err != nil {
// 		return err
// 	}
// 	exec.Command(execPath)
// }
