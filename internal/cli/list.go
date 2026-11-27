package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/martineoficial/skc/internal/sshkey"
)

func runList(_ io.Reader, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = flagUsage(stderr, "list", args)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "list: unexpected argument(s): %s\n", strings.Join(fs.Args(), " "))
		return exitUsage
	}

	keys, err := sshkey.ListPrivateKeys()
	if err != nil {
		cmdError(stderr, "list", err)
		return exitError
	}

	if len(keys) == 0 {
		fmt.Fprintln(stdout, "No private keys found in ~/.ssh.")
		return exitOK
	}

	fmt.Fprintf(stdout, "Found %d private key(s) in ~/.ssh:\n\n", len(keys))
	for _, k := range keys {
		fmt.Fprintf(stdout, "  %s\n", k.Path)
		fmt.Fprintf(stdout, "    algorithm: %s\n", k.Algorithm)
		fmt.Fprintf(stdout, "    format:    %s\n", k.Format)
	}
	return exitOK
}
