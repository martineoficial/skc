// Package app wires the CLI to the process environment.
package app

import (
	"os"

	"github.com/martineoficial/skc/internal/cli"
)

// Run is the top-level entry point. It calls cli.Run with os.Stdin,
// os.Args[1:], os.Stdout and os.Stderr, and returns the exit code for main.
func Run() int {
	return cli.Run(os.Stdin, os.Args[1:], os.Stdout, os.Stderr)
}
