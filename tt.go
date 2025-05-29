package main

import (
	"fmt"
	"os"

	"timbryan.dev/tt/utils"
)

func logUsage() {
	fmt.Println("Usage:")
	fmt.Println("* tt git-branch \"<branch_name>\"")
	fmt.Println("* tt git-remain")
	fmt.Println()
}

func main() {
	fmt.Println()
	fmt.Println("✨✨✨ Welcome to TimTils ✨✨✨")
	fmt.Println()
	command := ""
	// Program name + command + value
	// TODO: If no command, we could prompt user to choose from a list, then add arguement after selection
	// eg flow: [Choose a util: 1:git-branch],[Enter args here: "GC-6520_Track-CellsMerged-event"]
	if len(os.Args) < 2 {
		fmt.Println("please re-run tt and specify a util to run:")
		fmt.Println()
		logUsage()
		os.Exit(0)
	}

	command = os.Args[1]

	if command == "git-branch" {
		if len(os.Args) < 2 {
			fmt.Println("branch_name required")
			logUsage()
			os.Exit(1)
		}
		value := os.Args[2]
		utils.GitBranch(value)
		return
	}

	if command == "git-remain" {
		utils.GitReMain()
		return
	}

	fmt.Printf("Unknown command: %s\n", command)
	logUsage()
	os.Exit(1)

}
