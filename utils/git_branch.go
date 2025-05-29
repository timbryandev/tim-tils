package utils

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

func GitBranch(branchName string) {
	reGcTicket := regexp.MustCompile(`GC-\d+[\s_-]`)
	str := strings.Join(strings.Split(branchName, " "), "-")
	str = reGcTicket.ReplaceAllStringFunc(str, func(match string) string {
		return strings.TrimSuffix(match, "-") + "_"
	})
	fmt.Printf("Proceed creating new branch \"%s\"? [y/n] ", str)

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
