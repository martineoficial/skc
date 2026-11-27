// Package gitcfg reads and writes Git configuration values.
package gitcfg

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Available reports whether the git binary is present in PATH.
func Available() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

// GetGlobal returns the value of a global git config key (e.g. "user.name").
// Returns ("", nil) if the key is not set.
func GetGlobal(key string) (string, error) {
	if key == "" {
		return "", fmt.Errorf("key is required")
	}
	cmd := exec.Command("git", "config", "--global", "--get", key)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 1 {
			// exit 1 from `git config --get` means "key not set"
			return "", nil
		}
		return "", fmt.Errorf("git config --get %s: %w: %s", key, err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

// SetGlobal writes a global git config key, replacing any existing entries
// (including duplicates). It verifies the write by reading the value back.
func SetGlobal(key, value string) error {
	if key == "" {
		return fmt.Errorf("key is required")
	}
	if value == "" {
		return fmt.Errorf("value is required")
	}

	cmd := exec.Command("git", "config", "--global", "--replace-all", key, value)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git config --global --replace-all %s: %w: %s", key, err, strings.TrimSpace(stderr.String()))
	}

	got, err := GetGlobal(key)
	if err != nil {
		return fmt.Errorf("verify %s: %w", key, err)
	}
	if got != value {
		return fmt.Errorf("verify %s: expected %q, got %q", key, value, got)
	}
	return nil
}
