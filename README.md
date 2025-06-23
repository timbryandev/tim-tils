# TimTils (tt)

A personal collection of command-line utilities written in Go.

## Overview

`tt` is a CLI tool, build in GoLang, designed to automate and simplify various development tasks. It's also learning oppertunity for me so it will be rough around the edges while I find me feet with Go.

## Utilities

Simply run `tt` with no arguments and you'll get a nice menu displaying all the utilities on offer and example usage.

A short list of named utilites would include:
* `tt git-branch` - take a string and converts it into a GIT-friendly string
* `tt git-force-ci` - will trigger an ammend commit with 0 changes, then force push to origin, which should retrigger any CI processes without needing to make any additional changes
* `tt git-pr-url` - logs a url in the terminal that links you directly to a GitHub PR for your current branch (if there is one)
* `tt git-remain` - resets all the changes on your `main` branch for when you accidentally screw up the git history/commits locally

## Building

### Prerequisites

*   Go (version 1.24.1 or as specified in `go.mod`)
*   Git (for the `git-branch` functionality to interact with Git)

### Local development

To build the executable `tt` in your current directory.

```bash
go build
./tt git-branch "a branch name"
```

The `tt-dev` script is available for development purposes. It will build `tt` from source and execute it - you just need to add a command and arguments.

For example:
```sh
./tt-dev git-branch "a branch name"
```

### Producing finshed builds/installing

Simply run `go install` to install `tt` in your `~/go/bin` folder

Add an alias for it in your terminal environment of choice (such as `~./bashrc`, `~./zshrc` etc)
```sh
alias tt='~/go/bin/tt'
```

Then you can simply call `tt` from anywhere whith whatever command and args you like:
```sh
tt git-branch "a branch name"
```

## Contributing

This is a personal project, but suggestions or ideas are welcome via issues.

---
