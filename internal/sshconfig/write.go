package sshconfig

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// WriteOptions describes how to update an IdentityFile inside a Host block.
type WriteOptions struct {
	ConfigPath string
	Block      HostBlock
	NewKeyPath string
}

// WriteResult reports what was done, useful for CLI output.
type WriteResult struct {
	BackupPath string // absolute path to the .bak file
	Inserted   bool   // true if IdentityFile was added (block had none)
	Replaced   bool   // true if an existing IdentityFile was replaced
}

// WriteIdentityFile rewrites the config so that the given Host block points
// to NewKeyPath. A backup is created at <config>.bak before writing.
// The file is written atomically (temp file + rename) with 0600 permissions.
func WriteIdentityFile(opts WriteOptions) (WriteResult, error) {
	if opts.ConfigPath == "" {
		return WriteResult{}, fmt.Errorf("config path is required")
	}
	if opts.NewKeyPath == "" {
		return WriteResult{}, fmt.Errorf("new key path is required")
	}

	lines, err := readLines(opts.ConfigPath)
	if err != nil {
		return WriteResult{}, err
	}

	newLines, result, err := applyIdentityFile(lines, opts.Block, opts.NewKeyPath)
	if err != nil {
		return WriteResult{}, err
	}

	backupPath := opts.ConfigPath + ".bak"
	if err := copyFile(opts.ConfigPath, backupPath); err != nil {
		return WriteResult{}, fmt.Errorf("create backup: %w", err)
	}
	result.BackupPath = backupPath

	if err := writeAtomic(opts.ConfigPath, newLines); err != nil {
		return WriteResult{}, err
	}

	return result, nil
}

// applyIdentityFile edits lines in place for the given block and returns the
// new slice plus a WriteResult indicating whether an entry was inserted or
// replaced. Lines outside the block are untouched.
func applyIdentityFile(lines []string, block HostBlock, newKeyPath string) ([]string, WriteResult, error) {
	if block.StartLine < 0 || block.EndLine > len(lines) || block.StartLine >= block.EndLine {
		return nil, WriteResult{}, fmt.Errorf("invalid block range [%d:%d]", block.StartLine, block.EndLine)
	}

	// Look for the first IdentityFile line inside the block.
	targetIdx := -1
	for i := block.StartLine + 1; i < block.EndLine; i++ {
		keyword, _ := splitDirective(strings.TrimSpace(lines[i]))
		if strings.EqualFold(keyword, "identityfile") {
			targetIdx = i
			break
		}
	}

	indentStr := detectIndent(lines, block.StartLine+1, block.EndLine)
	newLine := fmt.Sprintf("%sIdentityFile %s", indentStr, newKeyPath)

	if targetIdx >= 0 {
		// Replace the existing line, and remove any subsequent IdentityFile
		// lines within the same block so the block ends up with exactly one.
		out := make([]string, 0, len(lines))
		out = append(out, lines[:targetIdx]...)
		out = append(out, newLine)
		for i := targetIdx + 1; i < len(lines); i++ {
			if i < block.EndLine {
				keyword, _ := splitDirective(strings.TrimSpace(lines[i]))
				if strings.EqualFold(keyword, "identityfile") {
					continue
				}
			}
			out = append(out, lines[i])
		}
		return out, WriteResult{Replaced: true}, nil
	}

	// No IdentityFile in the block: insert right after the Host line.
	out := make([]string, 0, len(lines)+1)
	out = append(out, lines[:block.StartLine+1]...)
	out = append(out, newLine)
	out = append(out, lines[block.StartLine+1:]...)
	return out, WriteResult{Inserted: true}, nil
}

// detectIndent returns the leading whitespace used by the first non-empty
// directive in [start, end), or four spaces if none is found.
func detectIndent(lines []string, start, end int) string {
	for i := start; i < end; i++ {
		raw := lines[i]
		trimmed := strings.TrimLeft(raw, " \t")
		if trimmed == "" || trimmed == raw {
			continue
		}
		return raw[:len(raw)-len(trimmed)]
	}
	return "    "
}

// readLines returns the file contents split into lines, preserving whitespace.
func readLines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	normalized := strings.ReplaceAll(string(data), "\r\n", "\n")
	return strings.Split(strings.TrimSuffix(normalized, "\n"), "\n"), nil
}

// writeAtomic writes content to path via a temp file in the same directory,
// then renames it into place. Final permissions are 0600.
func writeAtomic(path string, lines []string) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".skc-config-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if _, err := tmp.WriteString(strings.Join(lines, "\n") + "\n"); err != nil {
		tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	// On Unix, this sets the file to 0600. On Windows, os.Chmod only
	// toggles the read-only bit; Unix-style permissions do not apply.
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename temp file: %w", err)
	}
	return nil
}

// copyFile copies src to dst with 0600 permissions, overwriting dst.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open %s: %w", src, err)
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("open %s: %w", dst, err)
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return fmt.Errorf("copy: %w", err)
	}
	return nil
}

// VerifyWithSSHG runs `ssh -G -F <configPath> <pattern>` and checks that the
// reported identityfile matches wantPath (expanded via ~ if necessary).
// It never reads stdin, so it cannot consume buffered input from the caller.
func VerifyWithSSHG(configPath, pattern, wantPath string) error {
	expanded := expandTilde(wantPath)

	cmd := exec.Command("ssh", "-G", "-F", configPath, pattern)
	cmd.Stdin = nil // do not inherit stdin under any circumstance
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ssh -G -F %s %s failed: %w", configPath, pattern, err)
	}

	for _, line := range strings.Split(buf.String(), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && strings.EqualFold(fields[0], "identityfile") {
			if fields[1] == expanded || fields[1] == wantPath {
				return nil
			}
		}
	}
	return fmt.Errorf("ssh -G -F %s %s did not report identityfile %s", configPath, pattern, wantPath)
}

// expandTilde replaces a leading "~/" with the user's home directory.
func expandTilde(path string) string {
	if !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~/"))
}
