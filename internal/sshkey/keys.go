// Package sshkey provides helpers to locate and manage SSH key files.
package sshkey

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"net/mail"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// dirPerm is the permission required for the ~/.ssh directory.
const dirPerm os.FileMode = 0o700

// unknownValue is reported when a key's format or algorithm cannot be detected.
const unknownValue = "unknown"

// SSHDirPath returns the absolute path to the user's SSH directory (~/.ssh).
// It does not create the directory and does not check whether it exists.
func SSHDirPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".ssh"), nil
}

// EnsureSSHDir makes sure the SSH directory exists with 0700 permissions.
// It returns the absolute path to the directory.
// If the path exists but is not a directory, it returns an error.
// If the path exists as a directory with different permissions, it leaves
// the permissions untouched (we do not silently change what the user set).
func EnsureSSHDir() (string, error) {
	dir, status, err := Stat()
	if err != nil {
		return "", err
	}
	switch status {
	case DirExists:
		return dir, nil
	case DirMissing:
		if err := os.MkdirAll(dir, dirPerm); err != nil {
			return "", fmt.Errorf("create %s: %w", dir, err)
		}
		return dir, nil
	default:
		return "", fmt.Errorf("%s exists but is not a directory", dir)
	}
}

// DirStatus describes the current state of the SSH directory.
type DirStatus int

const (
	// DirMissing means the path does not exist.
	DirMissing DirStatus = iota
	// DirExists means the path exists and is a directory.
	DirExists
	// DirInvalid means the path exists but is not a directory.
	DirInvalid
)

// String returns a human-readable representation of the directory status.
func (s DirStatus) String() string {
	switch s {
	case DirExists:
		return "exists"
	case DirInvalid:
		return "exists but is not a directory"
	default:
		return "missing"
	}
}

// Stat inspects the SSH directory without creating it.
// It returns the resolved path and its status.
func Stat() (string, DirStatus, error) {
	dir, err := SSHDirPath()
	if err != nil {
		return "", DirMissing, err
	}

	info, statErr := os.Stat(dir)
	switch {
	case statErr == nil:
		if info.IsDir() {
			return dir, DirExists, nil
		}
		return dir, DirInvalid, nil
	case errors.Is(statErr, fs.ErrNotExist):
		return dir, DirMissing, nil
	default:
		return dir, DirMissing, fmt.Errorf("stat %s: %w", dir, statErr)
	}
}

// KeyInfo describes a private key file found in the SSH directory.
type KeyInfo struct {
	Path      string // absolute path to the private key file
	Format    string // file format: "OPENSSH", "RSA", "EC", "DSA", "PKCS8", "ENCRYPTED" or "unknown"
	Algorithm string // algorithm from the .pub file: "ed25519", "rsa", "ecdsa", or "unknown"
}

// ListPrivateKeys scans the SSH directory and returns private key files,
// sorted by path. It does not fail when the directory is missing; it returns
// an empty slice in that case.
func ListPrivateKeys() ([]KeyInfo, error) {
	dir, status, err := Stat()
	if err != nil {
		return nil, err
	}
	if status == DirMissing {
		return []KeyInfo{}, nil
	}
	if status != DirExists {
		return nil, fmt.Errorf("%s is not a directory", dir)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}

	var keys []KeyInfo
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".pub") {
			continue
		}
		full := filepath.Join(dir, name)
		format, ok := detectPrivateKey(full)
		if !ok {
			continue
		}
		algorithm := detectAlgorithm(full + ".pub")
		keys = append(keys, KeyInfo{Path: full, Format: format, Algorithm: algorithm})
	}

	sort.Slice(keys, func(i, j int) bool { return keys[i].Path < keys[j].Path })
	return keys, nil
}

// readFirstLine returns the first line of the file at path.
func readFirstLine(path string) (string, bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	if !scanner.Scan() {
		return "", false
	}
	return scanner.Text(), true
}

// detectPrivateKey reads the first line of path and reports whether it
// looks like a PEM/OpenSSH private key. It returns the detected file format.
func detectPrivateKey(path string) (string, bool) {
	first, ok := readFirstLine(path)
	if !ok {
		return "", false
	}

	const begin = "-----BEGIN "
	const end = " PRIVATE KEY-----"
	if !strings.HasPrefix(first, begin) || !strings.HasSuffix(first, end) {
		return "", false
	}
	// "-----BEGIN PRIVATE KEY-----" (unencrypted PKCS#8) has no type word
	// between the markers, so begin and end share the space.
	if len(first) < len(begin)+len(end) {
		return "PKCS8", true
	}
	format := strings.TrimSuffix(strings.TrimPrefix(first, begin), end)
	return format, true
}

// detectAlgorithm reads the .pub file and returns the algorithm name
// (ed25519, rsa, ecdsa, etc.) from the prefix of the first line.
// Returns "unknown" if the file cannot be read or the prefix is unrecognized.
func detectAlgorithm(pubPath string) string {
	first, ok := readFirstLine(pubPath)
	if !ok {
		return unknownValue
	}

	switch {
	case strings.HasPrefix(first, "ssh-ed25519 "):
		return "ed25519"
	case strings.HasPrefix(first, "ssh-rsa "):
		return "rsa"
	case strings.HasPrefix(first, "ecdsa-sha2-"):
		return "ecdsa"
	case strings.HasPrefix(first, "ssh-dss "):
		return "dsa"
	case strings.HasPrefix(first, "sk-ssh-ed25519@"):
		return "sk-ed25519"
	case strings.HasPrefix(first, "sk-ecdsa-sha2-nistp256@"):
		return "sk-ecdsa"
	default:
		return unknownValue
	}
}

// ExpandPath replaces a leading "~" or "~/" with the user's home directory.
// Other paths are returned unchanged.
func ExpandPath(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home: %w", err)
	}
	if path == "~" {
		return home, nil
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~/")), nil
}

// StatPath returns the FileInfo for path, or an error if it does not exist.
func StatPath(path string) (os.FileInfo, error) {
	return os.Stat(path)
}

// ReadPublicKeyEmail reads the comment from pubPath and returns an email
// address if the comment parses as one. Returns "" otherwise.
func ReadPublicKeyEmail(pubPath string) string {
	line, ok := readFirstLine(pubPath)
	if !ok {
		return ""
	}
	return extractEmailFromComment(parsePublicKeyComment(line))
}

// parsePublicKeyComment extracts the comment from a "<type> <base64> [comment]" line.
func parsePublicKeyComment(line string) string {
	s := strings.TrimSpace(line)
	i := strings.IndexAny(s, " \t")
	if i < 0 {
		return ""
	}
	s = strings.TrimLeft(s[i:], " \t")
	i = strings.IndexAny(s, " \t")
	if i < 0 {
		return ""
	}
	return strings.TrimSpace(s[i:])
}

// extractEmailFromComment returns the normalized email address if comment
// parses as a valid address (e.g. "user@example.com" or "Name <user@example.com>").
func extractEmailFromComment(comment string) string {
	if comment == "" {
		return ""
	}
	addr, err := mail.ParseAddress(comment)
	if err != nil || !strings.Contains(addr.Address, "@") {
		return ""
	}
	return addr.Address
}
