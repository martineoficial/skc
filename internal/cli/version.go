package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime/debug"
	"strings"
)

// version is set at build time via -ldflags "-X github.com/martineoficial/skc/internal/cli.version=...".
var version = "dev"

func runVersion(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = flagUsage(stderr, "version", args)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "version: unexpected argument(s): %s\n", strings.Join(fs.Args(), " "))
		return exitUsage
	}

	fmt.Fprintf(stdout, "skc %s\n", currentVersion())
	return exitOK
}

func currentVersion() string {
	return resolveVersion(version, debug.ReadBuildInfo)
}

func resolveVersion(injected string, readBuildInfo func() (*debug.BuildInfo, bool)) string {
	if injected != "" && injected != "dev" {
		return injected
	}
	if readBuildInfo != nil {
		if info, ok := readBuildInfo(); ok && info != nil {
			v := info.Main.Version
			if v != "" && v != "(devel)" {
				return v
			}
		}
	}
	if injected != "" {
		return injected
	}
	return "dev"
}
