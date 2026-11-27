package sshkey

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// supportedKeyTypes lists the key types accepted by Generate.
var supportedKeyTypes = map[string]bool{
	"ed25519": true,
	"rsa":     true,
	"ecdsa":   true,
}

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
		return errors.New("key path is required")
	}
	if opts.Comment == "" {
		return errors.New("comment is required")
	}
	if !supportedKeyTypes[opts.KeyType] {
		return fmt.Errorf("unsupported key type %q (use ed25519, rsa or ecdsa)", opts.KeyType)
	}

	for _, p := range []string{opts.KeyPath, opts.KeyPath + ".pub"} {
		_, err := os.Stat(p)
		if err == nil {
			return fmt.Errorf("%s already exists", p)
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("stat %s: %w", p, err)
		}
	}

	if err := os.MkdirAll(filepath.Dir(opts.KeyPath), 0o700); err != nil {
		return fmt.Errorf("create directory for %s: %w", opts.KeyPath, err)
	}

	args := []string{
		"-t", opts.KeyType,
		"-f", opts.KeyPath,
		"-C", opts.Comment,
	}

	// Non-interactive: pass -N "" and do NOT wire stdin, so the command
	// cannot drain buffered input from the caller.
	if !opts.Passphrase {
		args = append(args, "-N", "")
	}

	cmd := exec.Command("ssh-keygen", args...)
	if opts.Passphrase {
		// Interactive: ssh-keygen will prompt for the passphrase.
		cmd.Stdin = opts.Stdin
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
	content := string(pub)
	if !strings.HasPrefix(content, "ssh-") &&
		!strings.HasPrefix(content, "ecdsa-") &&
		!strings.HasPrefix(content, "sk-") {
		return errors.New("public key looks invalid: unexpected prefix")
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
