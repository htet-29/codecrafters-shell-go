package main

import (
	"fmt"
	"os/exec"
)

func init() {
	BuiltIns["type"] = func(args []string) {
		if len(args) == 0 {
			fmt.Println("type requires an argument")
		}

		cmd := args[0]

		if _, found := BuiltIns[cmd]; found {
			fmt.Printf("%s is a shell builtin\n", cmd)
			return
		}

		exc, err := exec.LookPath(cmd)
		if err != nil {
			fmt.Printf("%s: not found\n", cmd)
		} else {
			fmt.Printf("%s is %s\n", cmd, exc)
		}
	}
}
