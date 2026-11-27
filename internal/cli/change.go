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

// changeAction enumerates the operations offered by `skc change`.
type changeAction int

const (
	actionChangeComment changeAction = iota
	actionChangePassphrase
)

// String returns a human-readable name for the action.
func (a changeAction) String() string {
	switch a {
	case actionChangeComment:
		return "comment"
	case actionChangePassphrase:
		return "passphrase"
	default:
		return "unknown"
	}
}

// changePlan holds the collected inputs for a change operation.
type changePlan struct {
	Key    sshkey.KeyInfo
	Action changeAction
	NewVal string // new comment (only for actionChangeComment)
}

var changeActionOptions = []string{
	"Change comment",
	"Change passphrase",
}

func runChange(stdin io.Reader, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("change", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = flagUsage(stderr, "change", args)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}

	keys, err := sshkey.ListPrivateKeys()
	if err != nil {
		cmdError(stderr, "change", err)
		return exitError
	}

	if len(keys) == 0 {
		fmt.Fprintln(stdout, "No private keys found in ~/.ssh.")
		return exitOK
	}

	p := ui.NewPrompter(stdin, stdout)

	key, err := selectKey(p, keys)
	if err != nil {
		cmdError(stderr, "change", err)
		return exitError
	}

	plan, err := collectChangePlan(p, key)
	if err != nil {
		cmdError(stderr, "change", err)
		return exitError
	}

	printChangePlan(stdout, plan)

	confirmed, err := p.AskYesNo("Proceed?", true)
	if err != nil {
		cmdError(stderr, "change", err)
		return exitError
	}
	if !confirmed {
		fmt.Fprintln(stdout, "Aborted.")
		return exitOK
	}

	switch plan.Action {
	case actionChangeComment:
		err = sshkey.ChangeComment(sshkey.ChangeCommentOptions{
			KeyPath:  plan.Key.Path,
			NewValue: plan.NewVal,
			Stdin:    stdin,
			Stdout:   stdout,
			Stderr:   stderr,
		})
	case actionChangePassphrase:
		err = sshkey.ChangePassphrase(sshkey.ChangePassphraseOptions{
			KeyPath: plan.Key.Path,
			Stdin:   stdin,
			Stdout:  stdout,
			Stderr:  stderr,
		})
	}
	if err != nil {
		cmdError(stderr, "change", err)
		return exitError
	}

	fmt.Fprintf(stdout, "Key updated: %s\n", plan.Key.Path)
	return exitOK
}

// selectKey prompts the user to choose one key among the given list.
// If there is only one key, it is selected automatically.
func selectKey(p *ui.Prompter, keys []sshkey.KeyInfo) (sshkey.KeyInfo, error) {
	if len(keys) == 1 {
		fmt.Fprintf(p.Writer(), "Using the only key found: %s\n", keys[0].Path)
		return keys[0], nil
	}

	labels := make([]string, len(keys))
	for i, k := range keys {
		labels[i] = fmt.Sprintf("%s (%s)", k.Path, k.Algorithm)
	}

	idx, err := p.AskChoice("Select key:", labels)
	if err != nil {
		return sshkey.KeyInfo{}, err
	}
	return keys[idx], nil
}

// collectChangePlan asks which action to perform and any action-specific input.
func collectChangePlan(p *ui.Prompter, key sshkey.KeyInfo) (changePlan, error) {
	plan := changePlan{Key: key}

	idx, err := p.AskChoice("Action:", changeActionOptions)
	if err != nil {
		return plan, err
	}
	plan.Action = changeAction(idx)

	if plan.Action == actionChangeComment {
		newComment, err := p.AskString("New comment", "")
		if err != nil {
			return plan, err
		}
		if strings.TrimSpace(newComment) == "" {
			return plan, fmt.Errorf("new comment is required")
		}
		plan.NewVal = newComment
	}

	return plan, nil
}

// printChangePlan prints a human-readable summary of the change.
func printChangePlan(w io.Writer, plan changePlan) {
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Summary:")
	fmt.Fprintf(w, "  key:    %s\n", plan.Key.Path)
	fmt.Fprintf(w, "  action: %s\n", plan.Action)
	if plan.Action == actionChangeComment {
		fmt.Fprintf(w, "  new comment: %s\n", plan.NewVal)
	}
	fmt.Fprintln(w)
}
