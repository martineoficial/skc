package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/martineoficial/skc/internal/sshkey"
	"github.com/martineoficial/skc/internal/ui"
)

// keyTypeOptions are the key types offered by `skc create`.
var keyTypeOptions = []string{"ed25519", "rsa", "ecdsa"}

// keyTypeDefaultFile maps each key type to its conventional default filename.
var keyTypeDefaultFile = map[string]string{
	"ed25519": "id_ed25519",
	"rsa":     "id_rsa",
	"ecdsa":   "id_ecdsa",
}

// createPlan holds the collected and validated inputs for a key creation.
type createPlan struct {
	KeyType    string
	KeyPath    string
	Comment    string
	Passphrase bool
}

func runCreate(stdin io.Reader, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("create", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = flagUsage(stderr, "create", args)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}

	sshDir, err := sshkey.SSHDirPath()
	if err != nil {
		cmdError(stderr, "create", err)
		return exitError
	}

	p := ui.NewPrompter(stdin, stdout)

	plan, err := collectCreatePlan(p, sshDir)
	if err != nil {
		cmdError(stderr, "create", err)
		return exitError
	}

	printCreatePlan(stdout, plan)

	confirmed, err := p.AskYesNo("Proceed?", true)
	if err != nil {
		cmdError(stderr, "create", err)
		return exitError
	}
	if !confirmed {
		fmt.Fprintln(stdout, "Aborted.")
		return exitOK
	}

	if _, err := sshkey.EnsureSSHDir(); err != nil {
		cmdError(stderr, "create", err)
		return exitError
	}

	err = sshkey.Generate(sshkey.GenerateOptions{
		KeyType:    plan.KeyType,
		KeyPath:    plan.KeyPath,
		Comment:    plan.Comment,
		Passphrase: plan.Passphrase,
		Stdin:      stdin,
		Stdout:     stdout,
		Stderr:     stderr,
	})
	if err != nil {
		cmdError(stderr, "create", err)
		return exitError
	}

	printCreatedKey(stdout, stderr, plan.KeyPath)
	maybeAddToAgent(plan, stdin, stdout, stderr)
	return exitOK
}

// collectCreatePlan runs the interactive prompts and validates the answers.
func collectCreatePlan(p *ui.Prompter, sshDir string) (createPlan, error) {
	var plan createPlan

	idx, err := p.AskChoice("Key type:", keyTypeOptions)
	if err != nil {
		return plan, err
	}
	plan.KeyType = keyTypeOptions[idx]

	defaultPath := filepath.Join(sshDir, keyTypeDefaultFile[plan.KeyType])
	rawPath, err := p.AskString("Key file path", defaultPath)
	if err != nil {
		return plan, err
	}
	path, err := expandHome(rawPath)
	if err != nil {
		return plan, err
	}
	plan.KeyPath = path

	comment, err := p.AskString("Comment (e.g. email)", "")
	if err != nil {
		return plan, err
	}
	if strings.TrimSpace(comment) == "" {
		return plan, fmt.Errorf("comment is required")
	}
	plan.Comment = comment

	usePass, err := p.AskYesNo("Protect with passphrase?", true)
	if err != nil {
		return plan, err
	}
	plan.Passphrase = usePass

	return plan, nil
}

// printCreatePlan prints a human-readable summary of the collected inputs.
func printCreatePlan(w io.Writer, plan createPlan) {
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Summary:")
	fmt.Fprintf(w, "  type:       %s\n", plan.KeyType)
	fmt.Fprintf(w, "  path:       %s\n", plan.KeyPath)
	fmt.Fprintf(w, "  comment:    %s\n", plan.Comment)
	fmt.Fprintf(w, "  passphrase: %v\n", plan.Passphrase)
	fmt.Fprintln(w)
}

// printCreatedKey reports details about a freshly created key pair.
func printCreatedKey(stdout, stderr io.Writer, keyPath string) {
	pubPath := keyPath + ".pub"

	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "Key created successfully.")
	fmt.Fprintf(stdout, "  private: %s\n", keyPath)
	fmt.Fprintf(stdout, "  public:  %s\n", pubPath)

	if fp, err := sshkey.Fingerprint(pubPath); err == nil {
		fmt.Fprintf(stdout, "  fingerprint: %s\n", fp)
	} else {
		fmt.Fprintf(stderr, "warning: could not compute fingerprint: %v\n", err)
	}

	if perms, err := sshkey.FilePermissions(keyPath); err == nil {
		fmt.Fprintf(stdout, "  permissions: %s", perms)
		if perms != "600" {
			fmt.Fprintf(stdout, "  (WARNING: expected 600)")
		}
		fmt.Fprintln(stdout)
	}

	if content, err := sshkey.ReadPublicKey(pubPath); err == nil {
		fmt.Fprintln(stdout)
		fmt.Fprintln(stdout, "Public key (copy to GitHub, servers, etc.):")
		fmt.Fprintln(stdout, content)
	}
}

// maybeAddToAgent loads the key into the ssh-agent when it has a passphrase.
// It never aborts the create flow: failures are reported as warnings.
func maybeAddToAgent(plan createPlan, stdin io.Reader, stdout, stderr io.Writer) {
	if !plan.Passphrase {
		return
	}

	fmt.Fprintln(stdout)
	if !sshkey.AgentRunning() {
		fmt.Fprintln(stderr, "warning: ssh-agent is not running (SSH_AUTH_SOCK not set).")
		fmt.Fprintf(stderr, "  Run: eval $(ssh-agent -s) && ssh-add %s\n", plan.KeyPath)
		return
	}

	f, ok := stdin.(*os.File)
	if !ok {
		fmt.Fprintln(stderr, "warning: cannot prompt for passphrase (stdin is not a terminal).")
		fmt.Fprintf(stderr, "  Run: ssh-add %s\n", plan.KeyPath)
		return
	}

	fmt.Fprintf(stdout, "Adding key to ssh-agent: %s\n", plan.KeyPath)
	if err := sshkey.AddToAgent(plan.KeyPath, f); err != nil {
		fmt.Fprintf(stderr, "warning: could not add key to ssh-agent: %v\n", err)
		fmt.Fprintf(stderr, "  Run: ssh-add %s\n", plan.KeyPath)
		return
	}
	fmt.Fprintln(stdout, "Key loaded into ssh-agent.")
}

// expandHome expands "~" or a leading "~/" to the user's home directory.
func expandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	if path == "~" {
		return home, nil
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~/")), nil
}
