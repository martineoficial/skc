package gitcfg

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func skipIfNoGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}
}

func setupFakeHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
	return home
}

func TestAvailable(t *testing.T) {
	// Available() reflects the real environment; just ensure it doesn't panic.
	_ = Available()
}

func TestGetGlobal_NotSet(t *testing.T) {
	skipIfNoGit(t)
	setupFakeHome(t)
	got, err := GetGlobal("user.name")
	if err != nil {
		t.Fatalf("GetGlobal: %v", err)
	}
	if got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestSetGlobal_ThenGet(t *testing.T) {
	skipIfNoGit(t)
	setupFakeHome(t)
	if err := SetGlobal("user.name", "Test User"); err != nil {
		t.Fatalf("SetGlobal: %v", err)
	}
	got, err := GetGlobal("user.name")
	if err != nil {
		t.Fatalf("GetGlobal: %v", err)
	}
	if got != "Test User" {
		t.Fatalf("got %q, want Test User", got)
	}
}

func TestSetGlobal_ReplacesAll(t *testing.T) {
	skipIfNoGit(t)
	setupFakeHome(t)
	// Set twice; the second must replace, not append.
	if err := SetGlobal("user.name", "First"); err != nil {
		t.Fatalf("first: %v", err)
	}
	if err := SetGlobal("user.name", "Second"); err != nil {
		t.Fatalf("second: %v", err)
	}
	got, err := GetGlobal("user.name")
	if err != nil {
		t.Fatalf("GetGlobal: %v", err)
	}
	if got != "Second" {
		t.Fatalf("got %q, want Second", got)
	}
}

func TestSetGlobal_EmptyKey(t *testing.T) {
	if err := SetGlobal("", "x"); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestSetGlobal_EmptyValue(t *testing.T) {
	if err := SetGlobal("user.name", ""); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestGetGlobal_EmptyKey(t *testing.T) {
	if _, err := GetGlobal(""); err == nil {
		t.Fatal("expected error, got nil")
	}
}
