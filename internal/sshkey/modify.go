package sshkey

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

var (
	errKeyPathRequired = errors.New("key path is required")
	errCommentMismatch = errors.New("public key does not reflect the new comment")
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
// Note: ssh-keygen -c does not support keys in legacy PEM format.
func ChangeComment(opts ChangeCommentOptions) error {
	if opts.KeyPath == "" {
		return errKeyPathRequired
	}
	if opts.NewValue == "" {
		return errors.New("new comment is required")
	}
	if strings.ContainsAny(opts.NewValue, "\r\n") {
		return errors.New("comment must be a single line")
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

	// Public key line format: "<type> <base64> <comment>".
	firstLine := strings.SplitN(strings.TrimRight(string(data), "\r\n"), "\n", 2)[0]
	parts := strings.SplitN(strings.TrimSpace(firstLine), " ", 3)
	if len(parts) < 3 || strings.TrimSpace(parts[2]) != opts.NewValue {
		return errCommentMismatch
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
		return errKeyPathRequired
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
