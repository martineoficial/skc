// Package cli implements the command-line interface for skc.
package cli

import (
	"fmt"
	"io"

	"github.com/martineoficial/skc/internal/deps"
	"github.com/martineoficial/skc/internal/sshkey"
)

// Exit codes used throughout the CLI.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// Run is the entry point of the CLI. It parses args (excluding the program
// name) and dispatches to the appropriate subcommand. It returns an exit code.
func Run(stdin io.Reader, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return exitUsage
	}

	cmd, rest := args[0], args[1:]

	switch cmd {
	case "list":
		return runList(stdin, rest, stdout, stderr)
	case "create":
		return runCreate(stdin, rest, stdout, stderr)
	case "change":
		return runChange(stdin, rest, stdout, stderr)
	case "test":
		return runTest(stdin, rest, stdout, stderr)
	case "switch":
		return runSwitch(stdin, rest, stdout, stderr)
	case "doctor":
		return runDoctor(stdin, rest, stdout, stderr)
	case "version", "-v", "--version":
		return runVersion(rest, stdout, stderr)
	case "help", "-h", "--help":
		printUsage(stdout)
		return exitOK
	default:
		fmt.Fprintf(stderr, "skc: unknown command %q\n\n", cmd)
		printUsage(stderr)
		return exitUsage
	}
}

// cmdError prints a subcommand-scoped error to stderr in the standard format.
func cmdError(w io.Writer, cmd string, err error) {
	fmt.Fprintf(w, "skc %s: %v\n", cmd, err)
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, `skc - SSH key manager

Usage:
  skc <command> [flags]

Commands:
  list      List existing SSH keys
  create    Create a new SSH key
  change    Change an existing SSH key (comment or passphrase)
  test      Test an SSH connection with a given key
  switch    Switch the active SSH key for a host
  doctor    Diagnose the SSH and Git environment
  version   Show the skc version
  help      Show this help message

Flags:
  -h, --help     Show this help message
  -v, --version  Show the skc version

Run "skc <command> -h" for command-specific help.`)
	printDeps(w, deps.Check())
}

func printDeps(w io.Writer, r deps.Result) {
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Environment:")
	fmt.Fprintf(w, "  ssh-keygen  %s\n", r.SSHKeygen)
	fmt.Fprintf(w, "  ssh         %s\n", r.SSH)
	fmt.Fprintf(w, "  git         %s\n", r.Git)

	dir, status, err := sshkey.Stat()
	if err != nil {
		fmt.Fprintf(w, "  ~/.ssh      error: %v\n", err)
	} else {
		fmt.Fprintf(w, "  ~/.ssh      %s (%s)\n", status, dir)
	}

	if !r.RequiredOK() {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "WARNING: required tools are missing. Commands may fail.")
	}
}
