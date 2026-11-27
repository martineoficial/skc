package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/martineoficial/skc/internal/sshkey"
	"github.com/martineoficial/skc/internal/ui"
)

// defaultTestHost is the default target for `skc test`.
const defaultTestHost = "git@github.com"

// testPlan holds the collected inputs for a connection test.
type testPlan struct {
	Key  sshkey.KeyInfo
	Host string
}

func runTest(stdin io.Reader, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = flagUsage(stderr, "test", args)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}

	keys, err := sshkey.ListPrivateKeys()
	if err != nil {
		cmdError(stderr, "test", err)
		return exitError
	}

	if len(keys) == 0 {
		fmt.Fprintln(stdout, "No private keys found in ~/.ssh.")
		return exitOK
	}

	p := ui.NewPrompter(stdin, stdout)

	key, err := selectKey(p, keys)
	if err != nil {
		cmdError(stderr, "test", err)
		return exitError
	}

	host, err := p.AskString("Host to test", defaultTestHost)
	if err != nil {
		cmdError(stderr, "test", err)
		return exitError
	}

	plan := testPlan{Key: key, Host: host}

	printTestPlan(stdout, plan)

	confirmed, err := p.AskYesNo("Proceed?", true)
	if err != nil {
		cmdError(stderr, "test", err)
		return exitError
	}
	if !confirmed {
		fmt.Fprintln(stdout, "Aborted.")
		return exitOK
	}

	fmt.Fprintf(stdout, "Testing connection to %s...\n\n", plan.Host)

	result, err := sshkey.TestConnection(sshkey.TestConnectionOptions{
		KeyPath: plan.Key.Path,
		Host:    plan.Host,
	})
	if err != nil {
		cmdError(stderr, "test", err)
		return exitError
	}

	printTestResult(stdout, plan, result)

	if result.Success {
		return exitOK
	}
	return exitError
}

// printTestPlan prints a human-readable summary of the test.
func printTestPlan(w io.Writer, plan testPlan) {
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Summary:")
	fmt.Fprintf(w, "  key:  %s\n", plan.Key.Path)
	fmt.Fprintf(w, "  host: %s\n", plan.Host)
	fmt.Fprintln(w)
}

// printTestResult prints the outcome of the connection test.
func printTestResult(w io.Writer, plan testPlan, result sshkey.TestConnectionResult) {
	if result.Success {
		fmt.Fprintln(w, "Result: SUCCESS")
	} else {
		fmt.Fprintln(w, "Result: FAILURE")
	}
	fmt.Fprintf(w, "Exit code: %d\n", result.ExitCode)
	if result.Output != "" {
		fmt.Fprintln(w, "Server response:")
		fmt.Fprintln(w, indent(result.Output, "  "))
	}
}

// indent prepends prefix to every line of s.
func indent(s, prefix string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}
