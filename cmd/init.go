package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func cmdInit(args []string) {
	cwd, err := os.Getwd()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "Failed to get current directory:", err)
		os.Exit(1)
	}

	repoName := filepath.Base(cwd)
	if len(args) == 1 {
		repoName = args[0]
	}

	home, err := os.UserHomeDir()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "Failed to get home directory:", err)
		os.Exit(1)
	}

	barePath := filepath.Join(home, "Library", "Mobile Documents", "com~apple~CloudDocs", "icloud-git-repos", repoName+".git")

	if err := os.MkdirAll(barePath, 0755); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "could not create repo directory:", err)
		os.Exit(1)
	}

	if err := exec.Command("git", "init", "--bare", barePath).Run(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "git init --bare failed:", err)
		os.Exit(1)
	}

	if err := exec.Command("git", "init").Run(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "git init failed:", err)
		os.Exit(1)
	}

	if err := exec.Command("git", "remote", "add", "origin", barePath).Run(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "git remote add failed:", err)
		os.Exit(1)
	}
}
