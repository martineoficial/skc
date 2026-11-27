package sshconfig

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Path returns the absolute path to ~/.ssh/config.
func Path() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".ssh", "config"), nil
}

// Read loads and parses ~/.ssh/config. If the file does not exist, it returns
// an empty Config (with Path set) and a nil error.
func Read() (*Config, error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}

	cfg := &Config{Path: path}

	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		cfg.Lines = append(cfg.Lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	cfg.Blocks = parseBlocks(cfg.Lines)
	return cfg, nil
}

// parseBlocks walks the given lines and returns the Host blocks found.
// A block starts at a "Host <pattern>" line and extends until the next
// "Host " line or EOF. Lines before the first "Host " are ignored.
func parseBlocks(lines []string) []HostBlock {
	var blocks []HostBlock
	var current *HostBlock

	flush := func(end int) {
		if current == nil {
			return
		}
		current.EndLine = end
		blocks = append(blocks, *current)
		current = nil
	}

	for i, raw := range lines {
		keyword, value := splitDirective(raw)

		switch strings.ToLower(keyword) {
		case "host":
			flush(i)
			current = &HostBlock{Pattern: value, StartLine: i}
		case "identityfile":
			if current != nil && current.IdentityFile == "" {
				current.IdentityFile = value
			}
		}
	}
	flush(len(lines))

	return blocks
}

// splitDirective returns the first token (the keyword) and the rest of the
// line (the value), both trimmed. Comments starting with "#" are stripped.
// The function handles leading whitespace on its own; callers do not need
// to trim the input first.
func splitDirective(line string) (string, string) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", ""
	}
	// Strip inline comments (naive: first '#' preceded by whitespace).
	if idx := strings.Index(line, " #"); idx >= 0 {
		line = strings.TrimSpace(line[:idx])
	}

	fields := strings.Fields(line)
	if len(fields) == 0 {
		return "", ""
	}
	keyword := fields[0]
	value := strings.TrimSpace(strings.Join(fields[1:], " "))
	return keyword, value
}
