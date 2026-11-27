package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/martineoficial/skc/internal/deps"
	"github.com/martineoficial/skc/internal/gitcfg"
	"github.com/martineoficial/skc/internal/sshconfig"
	"github.com/martineoficial/skc/internal/sshkey"
)

// doctorLevel is the severity of a doctor check.
type doctorLevel int

const (
	doctorOK doctorLevel = iota
	doctorWarn
	doctorFail
)

// String returns the label for the level.
func (l doctorLevel) String() string {
	switch l {
	case doctorOK:
		return "OK"
	case doctorWarn:
		return "WARN"
	default:
		return "FAIL"
	}
}

// doctorResult is a single diagnostic result.
type doctorResult struct {
	Level  doctorLevel
	Name   string
	Detail string
	Hint   string
}

func runDoctor(stdin io.Reader, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = flagUsage(stderr, "doctor", args)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}

	results := collectDoctorResults()

	failures := 0
	warnings := 0
	fmt.Fprintln(stdout, "skc doctor")
	fmt.Fprintln(stdout, "==========")
	for _, r := range results {
		fmt.Fprintf(stdout, "[%s] %s\n", r.Level, r.Name)
		if r.Detail != "" {
			fmt.Fprintf(stdout, "       %s\n", r.Detail)
		}
		if r.Hint != "" {
			fmt.Fprintf(stdout, "       hint: %s\n", r.Hint)
		}
		switch r.Level {
		case doctorFail:
			failures++
		case doctorWarn:
			warnings++
		}
	}
	fmt.Fprintln(stdout)
	if failures == 0 && warnings == 0 {
		fmt.Fprintln(stdout, "All checks passed.")
	} else {
		fmt.Fprintf(stdout, "%d failure(s), %d warning(s).\n", failures, warnings)
	}

	if failures > 0 {
		return exitError
	}
	return exitOK
}

// collectDoctorResults runs all checks and returns the results in order.
func collectDoctorResults() []doctorResult {
	var out []doctorResult
	out = append(out, checkTools()...)
	out = append(out, checkSSHDir()...)
	out = append(out, checkKeys()...)
	out = append(out, checkSSHConfig()...)
	out = append(out, checkGitIdentity()...)
	out = append(out, checkGitHubConnectivity())
	return out
}

func checkTools() []doctorResult {
	r := deps.Check()
	var out []doctorResult
	out = append(out, toolResult("ssh-keygen", r.SSHKeygen))
	out = append(out, toolResult("ssh", r.SSH))
	out = append(out, toolResult("git", r.Git))
	return out
}

func toolResult(name string, s deps.Status) doctorResult {
	if s == deps.Found {
		return doctorResult{Level: doctorOK, Name: "tool: " + name, Detail: "found"}
	}
	return doctorResult{
		Level:  doctorFail,
		Name:   "tool: " + name,
		Detail: "not found in PATH",
		Hint:   "install " + name + " and ensure it is in PATH",
	}
}

func checkSSHDir() []doctorResult {
	dir, status, err := sshkey.Stat()
	if err != nil {
		return []doctorResult{{
			Level:  doctorFail,
			Name:   "~/.ssh",
			Detail: fmt.Sprintf("error: %v", err),
		}}
	}
	switch status {
	case sshkey.DirExists:
		return []doctorResult{{Level: doctorOK, Name: "~/.ssh", Detail: dir}}
	case sshkey.DirMissing:
		return []doctorResult{{
			Level:  doctorWarn,
			Name:   "~/.ssh",
			Detail: "missing (" + dir + ")",
			Hint:   "run 'skc create' to create it, or mkdir -p ~/.ssh && chmod 700 ~/.ssh",
		}}
	default:
		return []doctorResult{{
			Level:  doctorFail,
			Name:   "~/.ssh",
			Detail: dir + " exists but is not a directory",
			Hint:   "remove or rename the file at that path",
		}}
	}
}

func checkKeys() []doctorResult {
	keys, err := sshkey.ListPrivateKeys()
	if err != nil {
		return []doctorResult{{
			Level:  doctorFail,
			Name:   "private keys",
			Detail: fmt.Sprintf("error: %v", err),
		}}
	}
	if len(keys) == 0 {
		return []doctorResult{{
			Level:  doctorWarn,
			Name:   "private keys",
			Detail: "none found in ~/.ssh",
			Hint:   "run 'skc create' to generate one",
		}}
	}

	var out []doctorResult
	for _, k := range keys {
		detail := fmt.Sprintf("%s (%s, %s)", k.Path, k.Algorithm, k.Format)
		level := doctorOK
		hint := ""

		if sshkey.AgentRunning() {
			loaded, err := sshkey.IsKeyInAgent(k.Path)
			switch {
			case err != nil:
				level = doctorWarn
				detail += " — agent query failed"
				hint = err.Error()
			case loaded:
				detail += " — loaded in ssh-agent"
			default:
				level = doctorWarn
				detail += " — not in ssh-agent"
				hint = "run: ssh-add " + k.Path
			}
		} else {
			level = doctorWarn
			detail += " — ssh-agent not running"
			hint = "run: eval $(ssh-agent -s) && ssh-add " + k.Path
		}

		out = append(out, doctorResult{Level: level, Name: "key: " + k.Path, Detail: detail, Hint: hint})
	}
	return out
}

func checkSSHConfig() []doctorResult {
	cfg, err := sshconfig.Read()
	if err != nil {
		return []doctorResult{{
			Level:  doctorFail,
			Name:   "~/.ssh/config",
			Detail: fmt.Sprintf("error: %v", err),
		}}
	}
	if len(cfg.Blocks) == 0 {
		return []doctorResult{{
			Level:  doctorWarn,
			Name:   "~/.ssh/config",
			Detail: "no Host blocks found",
			Hint:   "add a Host block or run 'skc switch' to create one",
		}}
	}

	var out []doctorResult
	out = append(out, doctorResult{
		Level:  doctorOK,
		Name:   "~/.ssh/config",
		Detail: fmt.Sprintf("%d Host block(s)", len(cfg.Blocks)),
	})
	for _, b := range cfg.Blocks {
		if b.IdentityFile == "" {
			out = append(out, doctorResult{
				Level:  doctorWarn,
				Name:   "Host " + b.Pattern,
				Detail: "no IdentityFile",
				Hint:   "run 'skc switch' to set one",
			})
			continue
		}
		expanded, err := sshkey.ExpandPath(b.IdentityFile)
		if err != nil {
			out = append(out, doctorResult{
				Level:  doctorWarn,
				Name:   "Host " + b.Pattern,
				Detail: "IdentityFile " + b.IdentityFile + " — cannot expand",
				Hint:   err.Error(),
			})
			continue
		}
		if _, err := sshkey.StatPath(expanded); err != nil {
			out = append(out, doctorResult{
				Level:  doctorWarn,
				Name:   "Host " + b.Pattern,
				Detail: "IdentityFile " + expanded + " — missing",
				Hint:   "run 'skc switch' to point to an existing key",
			})
			continue
		}
		out = append(out, doctorResult{
			Level:  doctorOK,
			Name:   "Host " + b.Pattern,
			Detail: "IdentityFile " + expanded,
		})
	}
	return out
}

func checkGitIdentity() []doctorResult {
	if !gitcfg.Available() {
		return []doctorResult{{
			Level:  doctorWarn,
			Name:   "git identity",
			Detail: "git not in PATH",
			Hint:   "install git to use identity checks",
		}}
	}

	var out []doctorResult
	name, err := gitcfg.GetGlobal("user.name")
	if err != nil || name == "" {
		out = append(out, doctorResult{
			Level:  doctorWarn,
			Name:   "git user.name",
			Detail: "not set",
			Hint:   "run: git config --global user.name 'Your Name'",
		})
	} else {
		out = append(out, doctorResult{Level: doctorOK, Name: "git user.name", Detail: name})
	}

	email, err := gitcfg.GetGlobal("user.email")
	if err != nil || email == "" {
		out = append(out, doctorResult{
			Level:  doctorWarn,
			Name:   "git user.email",
			Detail: "not set",
			Hint:   "run: git config --global user.email 'you@example.com'",
		})
	} else {
		out = append(out, doctorResult{Level: doctorOK, Name: "git user.email", Detail: email})
	}
	return out
}

func checkGitHubConnectivity() doctorResult {
	cfg, err := sshconfig.Read()
	if err != nil || len(cfg.Blocks) == 0 {
		return doctorResult{
			Level:  doctorWarn,
			Name:   "github.com connectivity",
			Detail: "skipped (no Host blocks in ~/.ssh/config)",
			Hint:   "configure ~/.ssh/config first",
		}
	}

	var block sshconfig.HostBlock
	found := false
	for _, b := range cfg.Blocks {
		if b.Pattern == "github.com" || b.Pattern == "github.com gh" {
			block = b
			found = true
			break
		}
	}
	if !found {
		return doctorResult{
			Level:  doctorWarn,
			Name:   "github.com connectivity",
			Detail: "skipped (no Host github.com block)",
			Hint:   "add a Host github.com block to ~/.ssh/config",
		}
	}
	if block.IdentityFile == "" {
		return doctorResult{
			Level:  doctorWarn,
			Name:   "github.com connectivity",
			Detail: "skipped (Host has no IdentityFile)",
			Hint:   "run 'skc switch' to set one",
		}
	}

	expanded, err := sshkey.ExpandPath(block.IdentityFile)
	if err != nil {
		return doctorResult{
			Level:  doctorWarn,
			Name:   "github.com connectivity",
			Detail: "skipped (cannot expand IdentityFile)",
			Hint:   err.Error(),
		}
	}

	result, err := sshkey.TestConnection(sshkey.TestConnectionOptions{
		KeyPath: expanded,
		Host:    "git@github.com",
	})
	if err != nil {
		return doctorResult{
			Level:  doctorWarn,
			Name:   "github.com connectivity",
			Detail: "test failed: " + err.Error(),
		}
	}
	if result.Success {
		return doctorResult{
			Level:  doctorOK,
			Name:   "github.com connectivity",
			Detail: "authenticated",
		}
	}
	return doctorResult{
		Level:  doctorWarn,
		Name:   "github.com connectivity",
		Detail: "not authenticated: " + result.Output,
		Hint:   "ensure the key is added to GitHub (Settings → SSH keys)",
	}
}
