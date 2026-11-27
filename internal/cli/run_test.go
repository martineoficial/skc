package cli

import (
	"bytes"
	"strings"
	"testing"
)

// runWithInput calls Run with the given input and returns exit code + output.
func runWithInput(t *testing.T, input string, args ...string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := Run(strings.NewReader(input), args, &out, &errOut)
	return code, out.String() + errOut.String()
}

func TestRun_NoArgs(t *testing.T) {
	code, out := runWithInput(t, "")
	if code != exitUsage {
		t.Fatalf("exit = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(out, "Usage:") {
		t.Fatalf("missing usage: %q", out)
	}
}

func TestRun_Help(t *testing.T) {
	code, out := runWithInput(t, "", "help")
	if code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	if !strings.Contains(out, "Commands:") {
		t.Fatalf("missing commands: %q", out)
	}
}

func TestRun_UnknownCommand(t *testing.T) {
	code, out := runWithInput(t, "", "bogus")
	if code != exitUsage {
		t.Fatalf("exit = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(out, "unknown command") {
		t.Fatalf("missing error: %q", out)
	}
}

func TestRunList_NoSSHDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	code, out := runWithInput(t, "", "list")
	if code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	if !strings.Contains(out, "No private keys found") {
		t.Fatalf("got %q", out)
	}
}

func TestRunList_WithKey(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	// Create a fake key in ~/.ssh
	sshDir := home + "/.ssh"
	if err := MkdirAllAndWrite(sshDir, "id_ed25519",
		"-----BEGIN OPENSSH PRIVATE KEY-----\nfake\n"); err != nil {
		t.Fatalf("setup: %v", err)
	}
	code, out := runWithInput(t, "", "list")
	if code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	if !strings.Contains(out, "Found 1 private key") {
		t.Fatalf("got %q", out)
	}
	if !strings.Contains(out, "algorithm: unknown") {
		t.Fatalf("expected unknown algorithm (no .pub): %q", out)
	}
}

func TestRunCreate_Aborted(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	// Inputs: type(Enter), path(Enter), comment(me@x), passphrase(n), proceed(n)
	input := "\n\nme@example.com\nn\nn\n"
	code, out := runWithInput(t, input, "create")
	if code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	if !strings.Contains(out, "Aborted.") {
		t.Fatalf("expected Aborted: %q", out)
	}
}

func TestRunCreate_MissingComment(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	// Inputs: type(Enter), path(Enter), comment(empty)
	input := "\n\n\n"
	code, out := runWithInput(t, input, "create")
	if code != exitError {
		t.Fatalf("exit = %d, want %d", code, exitError)
	}
	if !strings.Contains(out, "comment is required") {
		t.Fatalf("got %q", out)
	}
}

func TestRunChange_NoKeys(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	code, out := runWithInput(t, "", "change")
	if code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	if !strings.Contains(out, "No private keys found") {
		t.Fatalf("got %q", out)
	}
}

func TestRunTest_NoKeys(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	code, out := runWithInput(t, "", "test")
	if code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	if !strings.Contains(out, "No private keys found") {
		t.Fatalf("got %q", out)
	}
}

func TestRunSwitch_NoConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	// Create a fake key so the switch gets past the key check.
	sshDir := home + "/.ssh"
	if err := MkdirAllAndWrite(sshDir, "id_fake",
		"-----BEGIN OPENSSH PRIVATE KEY-----\nfake\n"); err != nil {
		t.Fatalf("setup: %v", err)
	}
	// Decline the "Create a new Host block?" prompt.
	code, out := runWithInput(t, "n\n", "switch")
	if code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	if !strings.Contains(out, "No Host blocks found") {
		t.Fatalf("got %q", out)
	}
	if !strings.Contains(out, "Aborted.") {
		t.Fatalf("got %q", out)
	}
}

func TestRunSwitch_NoKeys(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	// Config exists but no keys: switch should stop at the key check.
	if err := MkdirAllAndWrite(home+"/.ssh", "config",
		"Host github.com\n    IdentityFile ~/.ssh/id_x\n"); err != nil {
		t.Fatalf("setup: %v", err)
	}
	code, out := runWithInput(t, "", "switch")
	if code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	if !strings.Contains(out, "No private keys found") {
		t.Fatalf("got %q", out)
	}
}
