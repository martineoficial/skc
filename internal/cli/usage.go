package cli

import (
	"fmt"
	"io"
)

// usageFor writes the detailed help for a subcommand to w.
// It is called by flag.FlagSet.Usage when -h/--help is passed.
func usageFor(w io.Writer, cmd string) {
	switch cmd {
	case "list":
		printListUsage(w)
	case "create":
		printCreateUsage(w)
	case "change":
		printChangeUsage(w)
	case "test":
		printTestUsage(w)
	case "switch":
		printSwitchUsage(w)
	case "doctor":
		printDoctorUsage(w)
	case "version":
		printVersionUsage(w)
	default:
		fmt.Fprintf(w, "no help available for %q\n", cmd)
	}
}

// flagUsage returns a fs.Usage implementation that prints detailed help
// only when -h/--help is among the args. Otherwise it prints a one-line
// usage hint, suitable for flag parse errors.
func flagUsage(w io.Writer, cmd string, args []string) func() {
	return func() {
		for _, a := range args {
			if a == "-h" || a == "--help" {
				usageFor(w, cmd)
				return
			}
		}
		fmt.Fprintf(w, "Usage: skc %s [-h]\n", cmd)
		fmt.Fprintf(w, "Run 'skc %s -h' for details.\n", cmd)
	}
}

func printListUsage(w io.Writer) {
	fmt.Fprintln(w, `Usage: skc list

List existing private keys found in ~/.ssh.

For each key, prints the path, the algorithm and the key format
(OPENSSH, RSA, EC, DSA). Public keys (.pub), known_hosts, config and
authorized_keys are ignored.

Examples:
  skc list`)
}

func printCreateUsage(w io.Writer) {
	fmt.Fprintln(w, `Usage: skc create

Interactively create a new SSH key pair.

Prompts for:
  - key type (ed25519, rsa, ecdsa)
  - file path (defaults to ~/.ssh/id_<type>)
  - comment (required; usually your email)
  - whether to protect the key with a passphrase

An existing key at the target path is never overwritten.

Examples:
  skc create`)
}

func printChangeUsage(w io.Writer) {
	fmt.Fprintln(w, `Usage: skc change

Interactively change an existing SSH key.

Prompts for:
  - which key to modify (auto-selected if only one exists)
  - action: change comment or change passphrase

Changing the comment rewrites the private key and the .pub file (keys in
legacy PEM format are not supported). Changing the passphrase runs
ssh-keygen -p interactively (old passphrase is required).

Examples:
  skc change`)
}

func printTestUsage(w io.Writer) {
	fmt.Fprintln(w, `Usage: skc test

Test an SSH connection using a specific key.

Prompts for:
  - which key to use
  - target host (default: git@github.com)

Runs ssh with BatchMode and IdentitiesOnly so the test is deterministic.
GitHub's "successfully authenticated" message is treated as success
even though ssh exits with code 1.

Examples:
  skc test`)
}

func printSwitchUsage(w io.Writer) {
	fmt.Fprintln(w, `Usage: skc switch [--add] [--pattern NAME]

Change the IdentityFile associated with a Host block in ~/.ssh/config,
or create a new Host block.

Prompts for:
  - which Host block to edit (or fields for a new one)
  - which private key to associate

Flags:
  --add               Create a new Host block even if others exist
  --pattern NAME      Pattern for the new Host block (used with --add)

The previous config is saved as config.bak. The change is verified with
ssh -G before reporting success. If git is available, offers to sync
the global user.name and user.email after the switch (defaulting
user.email to the key's email comment when present).

Examples:
  skc switch
  skc switch --add --pattern gitlab.com`)
}

func printDoctorUsage(w io.Writer) {
	fmt.Fprintln(w, `Usage: skc doctor

Run diagnostics on the SSH and Git environment.

Checks:
  - external tools (ssh-keygen, ssh, git)
  - ~/.ssh directory (exists and is a directory)
  - private keys (algorithm, format, loaded in ssh-agent)
  - ~/.ssh/config (Host blocks, IdentityFile paths)
  - git identity (user.name, user.email)
  - connectivity to github.com

Reports each check with OK, WARN or FAIL. Exit code is non-zero only
if a check fails; warnings do not change the exit code.

Examples:
  skc doctor`)
}

func printVersionUsage(w io.Writer) {
	fmt.Fprintln(w, `Usage: skc version

Show the skc version.

Also available as:
  skc --version
  skc -v`)
}
