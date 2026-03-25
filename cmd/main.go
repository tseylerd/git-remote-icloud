package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		describeUsageAndExit()
	}
	if !gitInstalled() {
		_, _ = fmt.Fprintln(os.Stderr, "Git is not installed")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "init":
		cmdInit(os.Args[2:])
	default:
		_, _ = fmt.Fprintln(os.Stderr, "Unknown command: %s", os.Args[1])
		describeUsageAndExit()
	}
}

func describeUsageAndExit() {
	_, _ = fmt.Fprintln(os.Stderr, "Usage:\n icloud-git init <repo-name>")
	os.Exit(1)
}

func gitInstalled() bool {
	cmd := exec.Command("git", "version")
	if err := cmd.Run(); err != nil {
		return false
	}
	return true
}
