package sshkey

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// GenerateOptions describes how to invoke ssh-keygen.
type GenerateOptions struct {
	KeyType    string    // "ed25519", "rsa", "ecdsa"
	KeyPath    string    // absolute path to the private key file
	Comment    string    // -C value
	Passphrase bool      // if false, pass -N "" (empty passphrase)
	Stdin      io.Reader // passphrase prompt input (only used when Passphrase is true)
	Stdout     io.Writer
	Stderr     io.Writer
}

// Generate runs ssh-keygen to create a new key pair. It returns an error if
// the target already exists, if ssh-keygen fails, or if the resulting files
// do not look valid.
func Generate(opts GenerateOptions) error {
	if opts.KeyPath == "" {
		return fmt.Errorf("key path is required")
	}
	if opts.Comment == "" {
		return fmt.Errorf("comment is required")
	}

	for _, p := range []string{opts.KeyPath, opts.KeyPath + ".pub"} {
		if _, err := os.Stat(p); err == nil {
			return fmt.Errorf("%s already exists", p)
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("stat %s: %w", p, err)
		}
	}

	args := []string{
		"-t", opts.KeyType,
		"-f", opts.KeyPath,
		"-C", opts.Comment,
	}

	cmd := exec.Command("ssh-keygen", args...)

	if opts.Passphrase {
		// Interactive: ssh-keygen will prompt for the passphrase.
		cmd.Stdin = opts.Stdin
	} else {
		// Non-interactive: pass -N "" and do NOT wire stdin, so the
		// command cannot drain buffered input from the caller.
		cmd.Args = append(cmd.Args, "-N", "")
		cmd.Stdin = nil
	}

	cmd.Stdout = opts.Stdout
	cmd.Stderr = opts.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ssh-keygen failed: %w", err)
	}

	return validateGeneratedKey(opts.KeyPath)
}

// validateGeneratedKey ensures the private and public files exist and that
// the public file starts with a recognized key-type prefix.
func validateGeneratedKey(keyPath string) error {
	pubPath := keyPath + ".pub"

	if _, err := os.Stat(keyPath); err != nil {
		return fmt.Errorf("private key not found after generation: %w", err)
	}
	pub, err := os.ReadFile(pubPath)
	if err != nil {
		return fmt.Errorf("public key not found after generation: %w", err)
	}
	firstLine := string(pub)
	if !strings.HasPrefix(firstLine, "ssh-") &&
		!strings.HasPrefix(firstLine, "ecdsa-") &&
		!strings.HasPrefix(firstLine, "sk-") {
		return fmt.Errorf("public key looks invalid: unexpected prefix")
	}
	return nil
}

// Fingerprint returns the SHA256 fingerprint of the given public key file,
// as reported by ssh-keygen -lf. It returns the full line (bits, hash, comment).
func Fingerprint(pubPath string) (string, error) {
	cmd := exec.Command("ssh-keygen", "-lf", pubPath)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("ssh-keygen -lf %s: %w", pubPath, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// ReadPublicKey returns the trimmed contents of the public key file.
func ReadPublicKey(pubPath string) (string, error) {
	data, err := os.ReadFile(pubPath)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", pubPath, err)
	}
	return strings.TrimSpace(string(data)), nil
}

// FilePermissions returns the octal permission string for path (e.g. "600").
func FilePermissions(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("stat %s: %w", path, err)
	}
	return fmt.Sprintf("%03o", info.Mode().Perm()), nil
}
