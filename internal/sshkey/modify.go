package sshkey

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// ChangeCommentOptions describes how to change the comment of a key.
type ChangeCommentOptions struct {
	KeyPath  string
	NewValue string
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
}

// ChangeComment rewrites the comment of the given private key file using
// ssh-keygen -c. It verifies that the public file reflects the new comment.
func ChangeComment(opts ChangeCommentOptions) error {
	if opts.KeyPath == "" {
		return fmt.Errorf("key path is required")
	}
	if opts.NewValue == "" {
		return fmt.Errorf("new comment is required")
	}
	if _, err := os.Stat(opts.KeyPath); err != nil {
		return fmt.Errorf("stat %s: %w", opts.KeyPath, err)
	}

	cmd := exec.Command("ssh-keygen", "-c", "-C", opts.NewValue, "-f", opts.KeyPath)
	cmd.Stdin = opts.Stdin
	cmd.Stdout = opts.Stdout
	cmd.Stderr = opts.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ssh-keygen -c failed: %w", err)
	}

	pubPath := opts.KeyPath + ".pub"
	data, err := os.ReadFile(pubPath)
	if err != nil {
		return fmt.Errorf("read %s: %w", pubPath, err)
	}

	firstLine := strings.SplitN(strings.TrimRight(string(data), "\r\n"), "\n", 2)[0]
	fields := strings.Fields(firstLine)
	if len(fields) < 3 {
		return fmt.Errorf("public key does not reflect the new comment")
	}

	// Reconstruct the comment portion after "<type> <key> " while preserving spaces.
	idx := strings.Index(firstLine, fields[1])
	if idx < 0 {
		return fmt.Errorf("public key does not reflect the new comment")
	}
	rest := strings.TrimLeft(firstLine[idx+len(fields[1]):], " \t")
	if rest != opts.NewValue && !strings.HasSuffix(strings.TrimSpace(string(data)), opts.NewValue) {
		return fmt.Errorf("public key does not reflect the new comment")
	}
	return nil
}

// ChangePassphraseOptions describes how to change the passphrase of a key.
type ChangePassphraseOptions struct {
	KeyPath string
	Stdin   io.Reader
	Stdout  io.Writer
	Stderr  io.Writer
}

// ChangePassphrase runs ssh-keygen -p to change the passphrase of the key.
// ssh-keygen prompts for the old passphrase, the new one, and confirmation,
// all through the provided stdin/stdout.
func ChangePassphrase(opts ChangePassphraseOptions) error {
	if opts.KeyPath == "" {
		return fmt.Errorf("key path is required")
	}
	if _, err := os.Stat(opts.KeyPath); err != nil {
		return fmt.Errorf("stat %s: %w", opts.KeyPath, err)
	}

	cmd := exec.Command("ssh-keygen", "-p", "-f", opts.KeyPath)
	cmd.Stdin = opts.Stdin
	cmd.Stdout = opts.Stdout
	cmd.Stderr = opts.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ssh-keygen -p failed: %w", err)
	}
	return nil
}
