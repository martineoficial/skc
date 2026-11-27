package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// MkdirAllAndWrite creates dir (mode 0700) and writes content to dir/name
// (mode 0600). It is a test helper.
func MkdirAllAndWrite(dir, name, content string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("mkdir %s: %w", dir, err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// setHome points the user's home directory at a fresh temp dir for the
// duration of the test (HOME on Unix, USERPROFILE on Windows) and returns it.
func setHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	return home
}
