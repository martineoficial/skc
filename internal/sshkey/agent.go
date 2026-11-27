package sshkey

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// AgentStatus describes whether the key is loaded into the ssh-agent.
type AgentStatus int

const (
	// AgentNotRunning means SSH_AUTH_SOCK is not set.
	AgentNotRunning AgentStatus = iota
	// AgentNoKey means the agent is up, but the key is not loaded.
	AgentNoKey
	// AgentLoaded means the key is already loaded in the agent.
	AgentLoaded
)

// String returns a human-readable representation.
func (s AgentStatus) String() string {
	switch s {
	case AgentNotRunning:
		return "agent not running"
	case AgentNoKey:
		return "agent running, key not loaded"
	case AgentLoaded:
		return "key loaded"
	default:
		return "unknown"
	}
}

// AgentRunning reports whether SSH_AUTH_SOCK is set.
func AgentRunning() bool {
	return os.Getenv("SSH_AUTH_SOCK") != ""
}

func pubKeyToken(line string) string {
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) >= 2 {
		return fields[0] + " " + fields[1]
	}
	return strings.TrimSpace(line)
}

// IsKeyInAgent checks whether the public key derived from keyPath is loaded
// in the running ssh-agent. Returns (false, nil) if the agent is not running.
func IsKeyInAgent(keyPath string) (bool, error) {
	if !AgentRunning() {
		return false, nil
	}

	cmd := exec.Command("ssh-keygen", "-y", "-f", keyPath)
	out, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("derive public key: %w", err)
	}
	targetToken := pubKeyToken(string(out))

	list := exec.Command("ssh-add", "-L")
	var listOut, listErr bytes.Buffer
	list.Stdout = &listOut
	list.Stderr = &listErr
	if err := list.Run(); err != nil {
		if strings.Contains(listErr.String(), "The agent has no identities") {
			return false, nil
		}
		return false, fmt.Errorf("ssh-add -L: %w: %s", err, strings.TrimSpace(listErr.String()))
	}

	for _, line := range strings.Split(listOut.String(), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if pubKeyToken(line) == targetToken {
			return true, nil
		}
	}
	return false, nil
}

// AddToAgent runs ssh-add on keyPath, using stdin for the passphrase prompt.
// It returns an error if the agent is not running, and returns nil if the key
// is already loaded.
func AddToAgent(keyPath string, stdin *os.File) error {
	if !AgentRunning() {
		return fmt.Errorf("SSH_AUTH_SOCK is not set; the ssh-agent is not running")
	}
	loaded, err := IsKeyInAgent(keyPath)
	if err != nil {
		return err
	}
	if loaded {
		return nil
	}

	cmd := exec.Command("ssh-add", keyPath)
	cmd.Stdin = stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ssh-add %s: %w", keyPath, err)
	}
	return nil
}
