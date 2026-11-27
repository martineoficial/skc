//go:build !windows

package sshconfig

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRead_PermissionDenied(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping permission test in short mode")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)

	sshDir := filepath.Join(home, ".ssh")
	if err := os.MkdirAll(sshDir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	cfgPath := filepath.Join(sshDir, "config")
	if err := os.WriteFile(cfgPath, []byte("Host x\n"), 0o000); err != nil {
		t.Fatalf("write: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(cfgPath, 0o600) })

	if os.Geteuid() == 0 {
		t.Skip("root bypasses permissions")
	}

	if _, err := Read(); err == nil {
		t.Fatal("expected error reading unreadable config, got nil")
	}
}
