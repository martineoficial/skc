package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/martineoficial/skc/internal/gitcfg"
	"github.com/martineoficial/skc/internal/sshkey"
	"github.com/martineoficial/skc/internal/ui"
)

func setupGitSyncHome(t *testing.T, curName, curEmail string) string {
	t.Helper()
	if !gitcfg.Available() {
		t.Skip("git not in PATH")
	}
	home := setHome(t)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
	if curName != "" {
		if err := gitcfg.SetGlobal("user.name", curName); err != nil {
			t.Fatalf("SetGlobal user.name: %v", err)
		}
	}
	if curEmail != "" {
		if err := gitcfg.SetGlobal("user.email", curEmail); err != nil {
			t.Fatalf("SetGlobal user.email: %v", err)
		}
	}
	return home
}

func TestMaybeSyncGitIdentity_UsesKeyEmailDefault(t *testing.T) {
	home := setupGitSyncHome(t, "Diana", "personal@example.com")
	sshDir := filepath.Join(home, ".ssh")
	if err := MkdirAllAndWrite(sshDir, "id_work", fakeOpenSSHKey); err != nil {
		t.Fatalf("write key: %v", err)
	}
	if err := MkdirAllAndWrite(sshDir, "id_work.pub", "ssh-ed25519 AAAA work@company.com\n"); err != nil {
		t.Fatalf("write pub: %v", err)
	}

	key := sshkey.KeyInfo{Path: filepath.Join(sshDir, "id_work")}
	var out, errOut bytes.Buffer
	// Accept default [Y/n], keep user.name, accept default user.email, confirm [Y/n].
	p := ui.NewPrompter(strings.NewReader("\n\n\n\n"), &out)
	maybeSyncGitIdentity(p, &out, &errOut, key)

	if errOut.Len() != 0 {
		t.Fatalf("unexpected stderr: %q", errOut.String())
	}
	if !strings.Contains(out.String(), "Sync Git identity (user.name/user.email)? [Y/n]:") {
		t.Fatalf("expected [Y/n] prompt, got %q", out.String())
	}
	if !strings.Contains(out.String(), "New user.email [work@company.com]:") {
		t.Fatalf("expected key email default prompt, got %q", out.String())
	}
	gotEmail, err := gitcfg.GetGlobal("user.email")
	if err != nil {
		t.Fatalf("GetGlobal user.email: %v", err)
	}
	if gotEmail != "work@company.com" {
		t.Fatalf("user.email = %q, want %q", gotEmail, "work@company.com")
	}
}

func TestMaybeSyncGitIdentity_AllowsOverrideWhenKeyHasEmail(t *testing.T) {
	home := setupGitSyncHome(t, "Diana", "personal@example.com")
	sshDir := filepath.Join(home, ".ssh")
	if err := MkdirAllAndWrite(sshDir, "id_work", fakeOpenSSHKey); err != nil {
		t.Fatalf("write key: %v", err)
	}
	if err := MkdirAllAndWrite(sshDir, "id_work.pub", "ssh-ed25519 AAAA work@company.com\n"); err != nil {
		t.Fatalf("write pub: %v", err)
	}

	key := sshkey.KeyInfo{Path: filepath.Join(sshDir, "id_work")}
	var out, errOut bytes.Buffer
	p := ui.NewPrompter(strings.NewReader("\n\nother@company.com\n\n"), &out)
	maybeSyncGitIdentity(p, &out, &errOut, key)

	gotEmail, err := gitcfg.GetGlobal("user.email")
	if err != nil {
		t.Fatalf("GetGlobal user.email: %v", err)
	}
	if gotEmail != "other@company.com" {
		t.Fatalf("user.email = %q, want %q", gotEmail, "other@company.com")
	}
}

func TestMaybeSyncGitIdentity_NonEmailCommentKeepsDefaultNo(t *testing.T) {
	home := setupGitSyncHome(t, "Diana", "personal@example.com")
	sshDir := filepath.Join(home, ".ssh")
	if err := MkdirAllAndWrite(sshDir, "id_laptop", fakeOpenSSHKey); err != nil {
		t.Fatalf("write key: %v", err)
	}
	if err := MkdirAllAndWrite(sshDir, "id_laptop.pub", "ssh-ed25519 AAAA my-laptop\n"); err != nil {
		t.Fatalf("write pub: %v", err)
	}

	key := sshkey.KeyInfo{Path: filepath.Join(sshDir, "id_laptop")}
	var out, errOut bytes.Buffer
	// Empty input takes [y/N] default (no).
	p := ui.NewPrompter(strings.NewReader("\n"), &out)
	maybeSyncGitIdentity(p, &out, &errOut, key)

	if !strings.Contains(out.String(), "Sync Git identity (user.name/user.email)? [y/N]:") {
		t.Fatalf("expected [y/N] prompt, got %q", out.String())
	}
	if !strings.Contains(out.String(), "Git identity unchanged.") {
		t.Fatalf("expected unchanged message, got %q", out.String())
	}
	gotEmail, err := gitcfg.GetGlobal("user.email")
	if err != nil {
		t.Fatalf("GetGlobal user.email: %v", err)
	}
	if gotEmail != "personal@example.com" {
		t.Fatalf("user.email = %q, want unchanged", gotEmail)
	}
}
