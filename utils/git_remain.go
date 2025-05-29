package utils

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func GitReMain() {
	// Stash any changes before proceeding
	fmt.Printf("Stash changes on current branch before proceeding?: [y/n] ")
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("\nError reading input:", err)
		os.Exit(1)
	}

	choice := strings.TrimSpace(strings.ToLower(input))
	if choice == "y" {
		cmdStash := exec.Command("git", "stash")
		outputStash, errStash := cmdStash.CombinedOutput()
		if errStash != nil {
			fmt.Println("❌ Could not stash changes:", errStash)
			if len(outputStash) > 0 {
				fmt.Println(string(outputStash))
			}
			os.Exit(1)
		}
		fmt.Println(string(outputStash))
	}

	// Checkout main branch
	cmdCheckout := exec.Command("git", "checkout", "main")
	outputCheckout, errCheckout := cmdCheckout.CombinedOutput()
	if errCheckout != nil {
		fmt.Println("❌ Could not checkout main:", errCheckout)
		if len(outputCheckout) > 0 {
			fmt.Println(string(outputCheckout))
		}
		os.Exit(1)
	}
	fmt.Println(string(outputCheckout))

	// Reset to origin/HEAD
	cmdReset := exec.Command("git", "reset", "--hard", "origin/HEAD")
	outputReset, errReset := cmdReset.CombinedOutput()
	if errReset != nil {
		fmt.Println("❌ Could not reset to origin/HEAD:", errReset)
		if len(outputReset) > 0 {
			fmt.Println(string(outputReset))
		}
		os.Exit(1)
	}
	fmt.Println(string(outputReset))

	cmdPull := exec.Command("git", "pull")
	outputPull, errReset := cmdPull.CombinedOutput()
	if errReset != nil {
		fmt.Println("❌ Could not reset to origin/HEAD:", errReset)
		if len(outputPull) > 0 {
			fmt.Println(string(outputPull))
		}
		os.Exit(1)
	}
	fmt.Println(string(outputPull))

	os.Exit(0)
}
