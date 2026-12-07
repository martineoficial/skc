package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/martineoficial/skc/internal/gitcfg"
	"github.com/martineoficial/skc/internal/sshconfig"
	"github.com/martineoficial/skc/internal/sshkey"
	"github.com/martineoficial/skc/internal/ui"
)

// switchPlan holds the collected inputs for a switch operation.
type switchPlan struct {
	ConfigPath string
	Block      sshconfig.HostBlock
	NewKey     sshkey.KeyInfo
	IsNew      bool
}

func runSwitch(stdin io.Reader, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("switch", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = flagUsage(stderr, "switch", args)
	add := fs.Bool("add", false, "create a new Host block even if others exist")
	pattern := fs.String("pattern", "", "pattern for the new Host block (used with --add)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}

	cfg, err := sshconfig.Read()
	if err != nil {
		cmdError(stderr, "switch", err)
		return exitError
	}

	keys, err := sshkey.ListPrivateKeys()
	if err != nil {
		cmdError(stderr, "switch", err)
		return exitError
	}
	if len(keys) == 0 {
		fmt.Fprintln(stdout, "No private keys found in ~/.ssh.")
		return exitOK
	}

	p := ui.NewPrompter(stdin, stdout)

	block, isNew, aborted, err := resolveSwitchBlock(p, stdout, cfg, *add, *pattern)
	if err != nil {
		cmdError(stderr, "switch", err)
		return exitError
	}
	if aborted {
		fmt.Fprintln(stdout, "Aborted.")
		return exitOK
	}

	key, err := selectKey(p, keys)
	if err != nil {
		cmdError(stderr, "switch", err)
		return exitError
	}

	plan := switchPlan{
		ConfigPath: cfg.Path,
		Block:      block,
		NewKey:     key,
		IsNew:      isNew,
	}
	printSwitchPlan(stdout, plan)

	confirmed, err := p.AskYesNo("Proceed?", true)
	if err != nil {
		cmdError(stderr, "switch", err)
		return exitError
	}
	if !confirmed {
		fmt.Fprintln(stdout, "Aborted.")
		return exitOK
	}

	if err := applySwitchPlan(stdout, stderr, plan); err != nil {
		cmdError(stderr, "switch", err)
		return exitError
	}

	maybeSyncGitIdentity(p, stdout, stderr, key)

	return exitOK
}

func resolveSwitchBlock(p *ui.Prompter, stdout io.Writer, cfg *sshconfig.Config, add bool, presetPattern string) (sshconfig.HostBlock, bool, bool, error) {
	if add {
		block, err := collectNewHostBlock(p, presetPattern)
		return block, true, false, err
	}
	if len(cfg.Blocks) == 0 {
		fmt.Fprintf(stdout, "No Host blocks found in %s.\n", cfg.Path)
		create, err := p.AskYesNo("Create a new Host block?", true)
		if err != nil {
			return sshconfig.HostBlock{}, false, false, err
		}
		if !create {
			return sshconfig.HostBlock{}, false, true, nil
		}
		block, err := collectNewHostBlock(p, presetPattern)
		return block, true, false, err
	}
	block, err := selectHostBlock(p, cfg.Blocks)
	return block, false, false, err
}

func applySwitchPlan(stdout, stderr io.Writer, plan switchPlan) error {
	var (
		result sshconfig.WriteResult
		err    error
	)
	if plan.IsNew {
		result, err = sshconfig.AppendHostBlock(sshconfig.AppendOptions{
			ConfigPath:   plan.ConfigPath,
			Pattern:      plan.Block.Pattern,
			HostName:     plan.Block.HostName,
			User:         plan.Block.User,
			IdentityFile: plan.NewKey.Path,
		})
	} else {
		result, err = sshconfig.WriteIdentityFile(sshconfig.WriteOptions{
			ConfigPath: plan.ConfigPath,
			Block:      plan.Block,
			NewKeyPath: plan.NewKey.Path,
		})
	}
	if err != nil {
		return err
	}

	printWriteResult(stdout, stderr, result, plan)

	if err := sshconfig.VerifyWithSSHG(plan.ConfigPath, plan.Block.Pattern, plan.NewKey.Path); err != nil {
		fmt.Fprintf(stderr, "warning: %v\n", err)
		fmt.Fprintln(stderr, "The config was updated, but ssh -G did not confirm the new identity.")
		fmt.Fprintln(stderr, "Check the file manually if the change does not take effect.")
	} else {
		fmt.Fprintln(stdout, "Verified: ssh -G reports the new identity.")
	}
	return nil
}

// collectNewHostBlock prompts for the fields of a new Host block.
func collectNewHostBlock(p *ui.Prompter, presetPattern string) (sshconfig.HostBlock, error) {
	pattern := presetPattern
	if pattern == "" {
		var err error
		pattern, err = p.AskString("Host pattern", "github.com")
		if err != nil {
			return sshconfig.HostBlock{}, err
		}
	}
	hostName, err := p.AskString("HostName", pattern)
	if err != nil {
		return sshconfig.HostBlock{}, err
	}
	user, err := p.AskString("User", "git")
	if err != nil {
		return sshconfig.HostBlock{}, err
	}
	return sshconfig.HostBlock{Pattern: pattern, HostName: hostName, User: user}, nil
}

// selectHostBlock prompts the user to choose a Host block from the config.
func selectHostBlock(p *ui.Prompter, blocks []sshconfig.HostBlock) (sshconfig.HostBlock, error) {
	labels := make([]string, len(blocks))
	for i, b := range blocks {
		identity := b.IdentityFile
		if identity == "" {
			identity = "<none>"
		}
		labels[i] = fmt.Sprintf("%s  (IdentityFile: %s)", b.Pattern, identity)
	}

	idx, err := p.AskChoice("Select Host block:", labels)
	if err != nil {
		return sshconfig.HostBlock{}, err
	}
	return blocks[idx], nil
}

// printSwitchPlan prints a human-readable summary of the switch operation.
func printSwitchPlan(w io.Writer, plan switchPlan) {
	current := plan.Block.IdentityFile
	if current == "" {
		current = "<none>"
	}
	action := "update"
	if plan.IsNew {
		action = "create"
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Summary:")
	fmt.Fprintf(w, "  config:           %s\n", plan.ConfigPath)
	fmt.Fprintf(w, "  action:           %s Host block\n", action)
	fmt.Fprintf(w, "  host:             %s\n", plan.Block.Pattern)
	fmt.Fprintf(w, "  current identity: %s\n", current)
	fmt.Fprintf(w, "  new identity:     %s\n", plan.NewKey.Path)
	fmt.Fprintln(w)
}

// printWriteResult prints what was written and where the backup lives.
func printWriteResult(stdout, stderr io.Writer, result sshconfig.WriteResult, plan switchPlan) {
	action := "inserted"
	if result.Replaced {
		action = "replaced"
	}
	fmt.Fprintf(stdout, "Updated %s: %s IdentityFile for Host %q\n",
		plan.ConfigPath, action, plan.Block.Pattern)
	fmt.Fprintf(stdout, "New identity: %s\n", plan.NewKey.Path)
	if result.BackupPath != "" {
		fmt.Fprintf(stdout, "Backup:       %s\n", result.BackupPath)
	}
}

// maybeSyncGitIdentity offers to update the global git identity after a
// successful switch, but only if git is available. When the selected key's
// .pub comment contains an email address, it is suggested as the default.
func maybeSyncGitIdentity(p *ui.Prompter, stdout, stderr io.Writer, key sshkey.KeyInfo) {
	if !gitcfg.Available() {
		return
	}

	keyEmail := sshkey.ReadPublicKeyEmail(key.Path + ".pub")

	fmt.Fprintln(stdout)
	if keyEmail != "" {
		fmt.Fprintf(stdout, "Detected email from key comment: %s\n", keyEmail)
	}
	sync, err := p.AskYesNo("Sync Git identity (user.name/user.email)?", keyEmail != "")
	if err != nil {
		fmt.Fprintf(stderr, "warning: git sync prompt: %v\n", err)
		return
	}
	if !sync {
		fmt.Fprintln(stdout, "Git identity unchanged.")
		return
	}

	name, email, ok, err := collectGitIdentity(p, stdout, keyEmail)
	if err != nil {
		fmt.Fprintf(stderr, "warning: git sync: %v\n", err)
		return
	}
	if !ok {
		fmt.Fprintln(stdout, "Git identity unchanged.")
		return
	}

	if err := gitcfg.SetGlobal("user.name", name); err != nil {
		fmt.Fprintf(stderr, "warning: set user.name: %v\n", err)
		return
	}
	if err := gitcfg.SetGlobal("user.email", email); err != nil {
		fmt.Fprintf(stderr, "warning: set user.email: %v\n", err)
		return
	}

	fmt.Fprintln(stdout, "Git identity updated:")
	fmt.Fprintf(stdout, "  user.name:  %s\n", name)
	fmt.Fprintf(stdout, "  user.email: %s\n", email)
}

// collectGitIdentity reads current values, prompts for new ones (using
// keyEmail as the default email when present), and asks for confirmation.
// Returns ok=false if the user aborts.
func collectGitIdentity(p *ui.Prompter, stdout io.Writer, keyEmail string) (name, email string, ok bool, err error) {
	curName, err := gitcfg.GetGlobal("user.name")
	if err != nil {
		return "", "", false, fmt.Errorf("read user.name: %w", err)
	}
	curEmail, err := gitcfg.GetGlobal("user.email")
	if err != nil {
		return "", "", false, fmt.Errorf("read user.email: %w", err)
	}

	printGitCurrent(stdout, curName, curEmail)

	name, err = p.AskString("New user.name", curName)
	if err != nil {
		return "", "", false, err
	}
	if name == "" {
		return "", "", false, fmt.Errorf("user.name cannot be empty")
	}

	defaultEmail := curEmail
	if keyEmail != "" {
		defaultEmail = keyEmail
	}
	email, err = p.AskString("New user.email", defaultEmail)
	if err != nil {
		return "", "", false, err
	}
	if email == "" {
		return "", "", false, fmt.Errorf("user.email cannot be empty")
	}

	confirm, err := p.AskYesNo("Apply Git identity changes?", true)
	if err != nil {
		return "", "", false, err
	}
	return name, email, confirm, nil
}

// printGitCurrent prints the current git identity values.
func printGitCurrent(w io.Writer, name, email string) {
	if name == "" {
		name = "<not set>"
	}
	if email == "" {
		email = "<not set>"
	}
	fmt.Fprintln(w, "Current Git identity:")
	fmt.Fprintf(w, "  user.name:  %s\n", name)
	fmt.Fprintf(w, "  user.email: %s\n", email)
}
