package main

import (
	"fmt"
	"os"
	"os/exec"

	"timbryan.dev/tt/utils"
)

func logUsage() {
	fmt.Println("🧰 Usage:")
	fmt.Println("⭐ `tt git-branch <branch_name>`")
	fmt.Println("⭐ `tt git-force-ci`")
	fmt.Println("⭐ `tt git-pr-url`")
	fmt.Println("⭐ `tt git-remain <branch_name>` (branch_name optional - defaults to main)")
	fmt.Println()
}

func main() {
	fmt.Println()
	fmt.Print("\033[32m")
	fmt.Println("✨ Welcome to Tim's uTils ✨")
	fmt.Print("\033[0m") // Reset color at the end
	fmt.Println()
	command := ""
	// Program name + command + value
	// TODO: If no command, we could prompt user to choose from a list, then add arguement after selection
	// eg flow: [Choose a util: 1:git-branch],[Enter args here: "GC-6520_Track-CellsMerged-event"]
	if len(os.Args) < 2 {
		fmt.Print("\033[38;5;208m")
		fmt.Println("Re-run `tt` with the util you want to run:")
		fmt.Print("\033[0m") // Reset color at the end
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
		branchName := os.Args[2]
		utils.GitBranch(branchName)
		return
	}

	if command == "git-remain" {
		branchName := ""
		if len(os.Args) > 2 {
			branchName = os.Args[2]
		}
		utils.GitReMain(branchName)
		return
	}

	if command == "git-pr-url" {
		prURL, err := utils.GetGitHubPRURLFromBash()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating PR URL: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(prURL)

		return
	}

	if command == "git-force-ci" {
		// Create a command that attaches to the user's terminal
		cmd := exec.Command("git", "commit", "--amend")
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		// Run the first command and wait for it to complete
		err := cmd.Run()
		if err != nil {
			fmt.Printf("Error during git commit --amend: %v\n", err)
			return
		}

		// Now run the push force command
		pushCmd := exec.Command("git", "push", "--force")
		pushCmd.Stdin = os.Stdin
		pushCmd.Stdout = os.Stdout
		pushCmd.Stderr = os.Stderr

		err = pushCmd.Run()
		if err != nil {
			fmt.Printf("Error during git push --force: %v\n", err)
			return
		}

		return
	}

	fmt.Printf("Unknown command: %s\n", command)
	logUsage()
	os.Exit(1)

}
