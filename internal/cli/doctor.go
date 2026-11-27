package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/martineoficial/skc/internal/deps"
	"github.com/martineoficial/skc/internal/gitcfg"
	"github.com/martineoficial/skc/internal/sshconfig"
	"github.com/martineoficial/skc/internal/sshkey"
)

const (
	doctorSSHDirName    = "~/.ssh"
	doctorSSHConfigName = "~/.ssh/config"
	doctorGitHubName    = "github.com connectivity"
	doctorGitHubHost    = "github.com"
	doctorGitHubTarget  = "git@github.com"
	doctorIdentityLabel = "IdentityFile "
	doctorHostLabel     = "Host "
	doctorSwitchHint    = "run 'skc switch' to set one"
)

// testConnectionFn is a seam so tests can replace the network call.
var testConnectionFn = sshkey.TestConnection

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

func runDoctor(_ io.Reader, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = flagUsage(stderr, "doctor", args)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "doctor: unexpected argument(s): %s\n", strings.Join(fs.Args(), " "))
		return exitUsage
	}

	results := collectDoctorResults()

	failures := 0
	warnings := 0
	fmt.Fprintln(stdout, "skc doctor")
	fmt.Fprintln(stdout, "==========")
	for _, r := range results {
		fmt.Fprintf(stdout, "[%s] %s\n", r.Level, r.Name)
		printIndented(stdout, r.Detail, "")
		printIndented(stdout, r.Hint, "hint: ")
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

// printIndented prints text under a result line, keeping multi-line output aligned.
func printIndented(w io.Writer, text, prefix string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if i == 0 {
			fmt.Fprintf(w, "       %s%s\n", prefix, line)
			continue
		}
		fmt.Fprintf(w, "       %s%s\n", strings.Repeat(" ", len(prefix)), line)
	}
}

// collectDoctorResults runs all checks and returns the results in order.
func collectDoctorResults() []doctorResult {
	tools := deps.Check()

	// Read ~/.ssh/config once and share it between checks.
	cfg, cfgErr := sshconfig.Read()
	var blocks []sshconfig.HostBlock
	if cfgErr == nil {
		blocks = cfg.Blocks
	}

	var out []doctorResult
	out = append(out, checkTools(tools)...)
	out = append(out, checkSSHDir()...)
	out = append(out, checkKeys()...)
	out = append(out, checkSSHConfig(blocks, cfgErr)...)
	out = append(out, checkGitIdentity(tools.Git == deps.Found)...)
	out = append(out, checkGitHubConnectivity(blocks, cfgErr))
	return out
}

func checkTools(r deps.Result) []doctorResult {
	return []doctorResult{
		toolResult("ssh-keygen", r.SSHKeygen, true),
		toolResult("ssh", r.SSH, true),
		toolResult("git", r.Git, false),
	}
}

// toolResult reports a tool's availability. A missing required tool is a
// failure; a missing optional tool is only a warning.
func toolResult(name string, s deps.Status, required bool) doctorResult {
	if s == deps.Found {
		return doctorResult{Level: doctorOK, Name: "tool: " + name, Detail: "found"}
	}
	level := doctorWarn
	if required {
		level = doctorFail
	}
	return doctorResult{
		Level:  level,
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
			Name:   doctorSSHDirName,
			Detail: fmt.Sprintf("error: %v", err),
		}}
	}
	switch status {
	case sshkey.DirExists:
		return []doctorResult{{Level: doctorOK, Name: doctorSSHDirName, Detail: dir}}
	case sshkey.DirMissing:
		return []doctorResult{{
			Level:  doctorWarn,
			Name:   doctorSSHDirName,
			Detail: "missing (" + dir + ")",
			Hint:   "run 'skc create' to create it, or mkdir -p ~/.ssh && chmod 700 ~/.ssh",
		}}
	default:
		return []doctorResult{{
			Level:  doctorFail,
			Name:   doctorSSHDirName,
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
			Detail: "none found in " + doctorSSHDirName,
			Hint:   "run 'skc create' to generate one",
		}}
	}

	agentRunning := sshkey.AgentRunning()

	var out []doctorResult
	for _, k := range keys {
		detail := fmt.Sprintf("%s (%s, %s)", k.Path, k.Algorithm, k.Format)
		level := doctorOK
		hint := ""

		if agentRunning {
			loaded, err := sshkey.IsKeyInAgent(k.Path)
			switch {
			case err != nil:
				level = doctorWarn
				detail += " — agent query failed: " + err.Error()
				hint = "check that ssh-agent is working (ssh-add -l)"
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
			hint = "start ssh-agent, then run: ssh-add " + k.Path
		}

		out = append(out, doctorResult{Level: level, Name: "key: " + k.Path, Detail: detail, Hint: hint})
	}
	return out
}

func checkSSHConfig(blocks []sshconfig.HostBlock, readErr error) []doctorResult {
	if readErr != nil {
		return []doctorResult{{
			Level:  doctorFail,
			Name:   doctorSSHConfigName,
			Detail: fmt.Sprintf("error: %v", readErr),
		}}
	}
	if len(blocks) == 0 {
		return []doctorResult{{
			Level:  doctorWarn,
			Name:   doctorSSHConfigName,
			Detail: "no Host blocks found",
			Hint:   "add a Host block or run 'skc switch' to create one",
		}}
	}

	out := []doctorResult{{
		Level:  doctorOK,
		Name:   doctorSSHConfigName,
		Detail: fmt.Sprintf("%d Host block(s)", len(blocks)),
	}}
	for _, b := range blocks {
		out = append(out, checkHostBlock(b))
	}
	return out
}

// checkHostBlock validates the IdentityFile of a single Host block.
func checkHostBlock(b sshconfig.HostBlock) doctorResult {
	name := doctorHostLabel + b.Pattern

	if b.IdentityFile == "" {
		return doctorResult{
			Level:  doctorWarn,
			Name:   name,
			Detail: "no IdentityFile",
			Hint:   doctorSwitchHint,
		}
	}
	expanded, err := sshkey.ExpandPath(b.IdentityFile)
	if err != nil {
		return doctorResult{
			Level:  doctorWarn,
			Name:   name,
			Detail: doctorIdentityLabel + b.IdentityFile + " — cannot expand: " + err.Error(),
			Hint:   "check the IdentityFile path in " + doctorSSHConfigName,
		}
	}
	if _, err := sshkey.StatPath(expanded); err != nil {
		return doctorResult{
			Level:  doctorWarn,
			Name:   name,
			Detail: doctorIdentityLabel + expanded + " — missing",
			Hint:   "run 'skc switch' to point to an existing key",
		}
	}
	return doctorResult{
		Level:  doctorOK,
		Name:   name,
		Detail: doctorIdentityLabel + expanded,
	}
}

func checkGitIdentity(gitFound bool) []doctorResult {
	if !gitFound || !gitcfg.Available() {
		return []doctorResult{{
			Level:  doctorWarn,
			Name:   "git identity",
			Detail: "git not in PATH",
			Hint:   "install git to use identity checks",
		}}
	}

	return []doctorResult{
		gitValueResult("user.name", "git config --global user.name 'Your Name'"),
		gitValueResult("user.email", "git config --global user.email 'you@example.com'"),
	}
}

// gitValueResult checks that a global git config key is set.
func gitValueResult(key, setCmd string) doctorResult {
	name := "git " + key
	value, err := gitcfg.GetGlobal(key)
	if err != nil {
		return doctorResult{
			Level:  doctorWarn,
			Name:   name,
			Detail: "could not read: " + err.Error(),
			Hint:   "check your git installation and global config",
		}
	}
	if value == "" {
		return doctorResult{
			Level:  doctorWarn,
			Name:   name,
			Detail: "not set",
			Hint:   "run: " + setCmd,
		}
	}
	return doctorResult{Level: doctorOK, Name: name, Detail: value}
}

func githubResult(level doctorLevel, detail, hint string) doctorResult {
	return doctorResult{Level: level, Name: doctorGitHubName, Detail: detail, Hint: hint}
}

// findGitHubBlock returns the first Host block that lists github.com
// among its patterns (e.g. "github.com" or "github.com gh").
func findGitHubBlock(blocks []sshconfig.HostBlock) (sshconfig.HostBlock, bool) {
	for _, b := range blocks {
		for _, p := range strings.Fields(b.Pattern) {
			if p == doctorGitHubHost {
				return b, true
			}
		}
	}
	return sshconfig.HostBlock{}, false
}

func checkGitHubConnectivity(blocks []sshconfig.HostBlock, readErr error) doctorResult {
	if readErr != nil {
		return githubResult(doctorWarn,
			"skipped (cannot read "+doctorSSHConfigName+": "+readErr.Error()+")",
			"fix "+doctorSSHConfigName+" first")
	}
	if len(blocks) == 0 {
		return githubResult(doctorWarn,
			"skipped (no Host blocks in "+doctorSSHConfigName+")",
			"configure "+doctorSSHConfigName+" first")
	}

	block, found := findGitHubBlock(blocks)
	if !found {
		return githubResult(doctorWarn,
			"skipped (no Host github.com block)",
			"add a Host github.com block to "+doctorSSHConfigName)
	}
	if block.IdentityFile == "" {
		return githubResult(doctorWarn, "skipped (Host has no IdentityFile)", doctorSwitchHint)
	}

	expanded, err := sshkey.ExpandPath(block.IdentityFile)
	if err != nil {
		return githubResult(doctorWarn,
			"skipped (cannot expand IdentityFile: "+err.Error()+")",
			"check the IdentityFile path in "+doctorSSHConfigName)
	}

	result, err := testConnectionFn(sshkey.TestConnectionOptions{
		KeyPath: expanded,
		Host:    doctorGitHubTarget,
	})
	if err != nil {
		return githubResult(doctorWarn, "test failed: "+err.Error(), "")
	}
	if result.Success {
		return githubResult(doctorOK, "authenticated", "")
	}
	return githubResult(doctorWarn,
		"not authenticated: "+result.Output,
		"ensure the key is added to GitHub (Settings → SSH keys)")
}
