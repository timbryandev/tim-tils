package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

func logGitBranch(branchName string) {
	reGcTicket := regexp.MustCompile(`GC-\d+[\s_-]`)
	str := strings.Join(strings.Split(branchName, " "), "-")
	str = reGcTicket.ReplaceAllStringFunc(str, func(match string) string {
		return strings.TrimSuffix(match, "-") + "_"
	})
	fmt.Printf("Create new branch \"%s\": [y/n] ", str)

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("\nError reading input:", err)
		os.Exit(1)
	}

	choice := strings.TrimSpace(strings.ToLower(input))

	if choice == "y" {
		cmd := exec.Command("git", "checkout", "-b", str)
		output, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Println("❌ Could not create branch':", err)
			if len(output) > 0 {
				fmt.Println(string(output))
			}
			os.Exit(1)
		}

		fmt.Println(string(output))
	} else {
		fmt.Println("\nOperation cancelled.")
	}
	os.Exit(0)
}

func logUsage() {
	fmt.Println("Usage:")
	fmt.Println("  tt git-branch \"<branch_name>\"")
}

func main() {
	fmt.Println("Welcome to TimTils - my personal collection of hand-written utils in Go 😎")
	// Program name + command + value
	// TODO: If no command, we could prompt user to choose from a list, then add arguement after selection
	// eg flow: [Choose a util: 1:git-branch],[Enter args here: "GC-6520_Track-CellsMerged-event"]
	if len(os.Args) < 3 {
		logUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	value := os.Args[2]

	if command == "git-branch" {
		if value == "" { // This check might be redundant if len(os.Args) < 3 catches it
			fmt.Println("branch_name required")
			logUsage()
			os.Exit(1)
		}
		logGitBranch(value)
	} else {
		fmt.Printf("Unknown command: %s\n", command)
		logUsage()
		os.Exit(1)
	}
}
