package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

const fakeOpenSSHKey = "-----BEGIN OPENSSH PRIVATE KEY-----\nfake\n"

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

func TestRun_SubcommandHelp(t *testing.T) {
	for _, cmd := range []string{"list", "create", "change", "test", "switch", "doctor", "version"} {
		code, out := runWithInput(t, "", cmd, "-h")
		if code != exitOK {
			t.Errorf("%s -h: exit = %d, want %d", cmd, code, exitOK)
		}
		if !strings.Contains(out, "Usage: skc "+cmd) {
			t.Errorf("%s -h: missing usage: %q", cmd, out)
		}
	}
}

func TestRunList_NoSSHDir(t *testing.T) {
	setHome(t)
	code, out := runWithInput(t, "", "list")
	if code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	if !strings.Contains(out, "No private keys found") {
		t.Fatalf("got %q", out)
	}
}

func TestRunList_WithKey(t *testing.T) {
	home := setHome(t)
	sshDir := filepath.Join(home, ".ssh")
	if err := MkdirAllAndWrite(sshDir, "id_ed25519", fakeOpenSSHKey); err != nil {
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

func TestRunList_UnexpectedArg(t *testing.T) {
	setHome(t)
	code, out := runWithInput(t, "", "list", "extra")
	if code != exitUsage {
		t.Fatalf("exit = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(out, "unexpected argument") {
		t.Fatalf("got %q", out)
	}
}

func TestRunCreate_Aborted(t *testing.T) {
	setHome(t)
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
	setHome(t)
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
	setHome(t)
	code, out := runWithInput(t, "", "change")
	if code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	if !strings.Contains(out, "No private keys found") {
		t.Fatalf("got %q", out)
	}
}

func TestRunTest_NoKeys(t *testing.T) {
	setHome(t)
	code, out := runWithInput(t, "", "test")
	if code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	if !strings.Contains(out, "No private keys found") {
		t.Fatalf("got %q", out)
	}
}

func TestRunTest_RejectsOptionLikeHost(t *testing.T) {
	home := setHome(t)
	if err := MkdirAllAndWrite(filepath.Join(home, ".ssh"), "id_fake", fakeOpenSSHKey); err != nil {
		t.Fatalf("setup: %v", err)
	}
	// Single key is auto-selected; the next input is the host.
	code, out := runWithInput(t, "-oProxyCommand=x\n", "test")
	if code != exitError {
		t.Fatalf("exit = %d, want %d", code, exitError)
	}
	if !strings.Contains(out, "must not start with") {
		t.Fatalf("got %q", out)
	}
}

func TestRunSwitch_NoConfig(t *testing.T) {
	home := setHome(t)
	// Create a fake key so the switch gets past the key check.
	if err := MkdirAllAndWrite(filepath.Join(home, ".ssh"), "id_fake", fakeOpenSSHKey); err != nil {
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
	home := setHome(t)
	// Config exists but no keys: switch should stop at the key check.
	if err := MkdirAllAndWrite(filepath.Join(home, ".ssh"), "config",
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

func TestRunDoctor_EmptyHome(t *testing.T) {
	setHome(t)
	// The exit code depends on which tools exist on the machine running the
	// tests, so only the report content is asserted.
	_, out := runWithInput(t, "", "doctor")
	for _, want := range []string{"skc doctor", "[WARN] ~/.ssh", "private keys", "none found"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q: %q", want, out)
		}
	}
}

func TestRunDoctor_UnexpectedArg(t *testing.T) {
	setHome(t)
	code, out := runWithInput(t, "", "doctor", "extra")
	if code != exitUsage {
		t.Fatalf("exit = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(out, "unexpected argument") {
		t.Fatalf("got %q", out)
	}
}
