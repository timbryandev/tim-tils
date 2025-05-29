package main

import (
	"fmt"
	"os"

	"timbryan.dev/tt/utils"
)

func logUsage() {
	fmt.Println("Usage:")
	fmt.Println("  tt git-branch \"<branch_name>\"")
	fmt.Println()
}

func main() {
	fmt.Println()
	fmt.Println("✨✨✨ Welcome to TimTils ✨✨✨")
	fmt.Println()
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
		utils.GitBranch(value)
	} else {
		fmt.Printf("Unknown command: %s\n", command)
		logUsage()
		os.Exit(1)
	}
}
