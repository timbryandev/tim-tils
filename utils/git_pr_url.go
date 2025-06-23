package utils

import (
	"fmt"
	"os/exec"
	"strings"
)

// getGitHubPRURLFromBash executes the bash script and returns its output.
func GetGitHubPRURLFromBash() (string, error) {
	// The bash script we want to execute.
	// Note the backticks for command substitution: `git remote get-url origin`
	// and `git rev-parse --abbrev-ref HEAD`.
	// The regex is also embedded.
	bashScript := `
    remote_url=$(git remote get-url origin 2>/dev/null)
    branch_name=$(git rev-parse --abbrev-ref HEAD 2>/dev/null)

    if [[ -z "$remote_url" || -z "$branch_name" ]]; then
      echo "Error: Not in a Git repository or no branch found." >&2
      exit 1
    fi

    # Extract organization and repo name (supports https and ssh)
    if [[ "$remote_url" =~ github.com/([^/]+)/([^.]+)\.git ]]; then
      org_name="${BASH_REMATCH[1]}"
      repo_name="${BASH_REMATCH[2]}"
      echo "https://github.com/$org_name/$repo_name/compare/$branch_name"
    elif [[ "$remote_url" =~ ^git@github.com:([^/]+)/([^.]+)\.git$ ]]; then
        org_name="${BASH_REMATCH[1]}"
        repo_name="${BASH_REMATCH[2]}"
        echo "https://github.com/$org_name/$repo_name/compare/$branch_name"
    elif [[ "$remote_url" =~ github.com/([^/]+)/([^.]+)$ ]]; then
            org_name="${BASH_REMATCH[1]}"
            repo_name="${BASH_REMATCH[2]}"
            echo "https://github.com/$org_name/$repo_name/compare/$branch_name"
    elif [[ "$remote_url" =~ ^git@github.com:([^/]+)/([^.]+)$ ]]; then
            org_name="${BASH_REMATCH[1]}"
            repo_name="${BASH_REMATCH[2]}"
            echo "https://github.com/$org_name/$repo_name/compare/$branch_name"
    else
      echo "Error: Not a GitHub remote origin." >&2
      exit 1
    fi
    `

	// Create a new command to run bash with the script string
	cmd := exec.Command("bash", "-c", bashScript)

	// Capture stdout and stderr
	output, err := cmd.CombinedOutput()
	if err != nil {
		// If the bash script exits with an error, err will be a *exec.ExitError
		// We can still get its output to show the user the script's error message.
		return "", fmt.Errorf("bash script execution failed: %s (Exit Status: %s)", strings.TrimSpace(string(output)), err)
	}

	return strings.TrimSpace(string(output)), nil
}
