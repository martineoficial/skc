package sshkey

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// TestConnectionOptions describes a connection test.
type TestConnectionOptions struct {
	KeyPath string // absolute path to the private key
	Host    string // e.g. "git@github.com"
	Timeout int    // seconds; <= 0 defaults to 5
}

// TestConnectionResult holds the outcome of a connection test.
type TestConnectionResult struct {
	Success  bool
	ExitCode int
	Output   string // combined stdout + stderr from ssh
}

// TestConnection runs ssh -T with the given key and host, and interprets the
// result. GitHub returns exit code 1 on success, so the interpretation looks
// for the "successfully authenticated" marker in addition to the exit code.
func TestConnection(opts TestConnectionOptions) (TestConnectionResult, error) {
	if opts.KeyPath == "" {
		return TestConnectionResult{}, fmt.Errorf("key path is required")
	}
	if opts.Host == "" {
		return TestConnectionResult{}, fmt.Errorf("host is required")
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 5
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout+5)*time.Second)
	defer cancel()

	args := []string{
		"-T",
		"-o", "BatchMode=yes",
		"-o", fmt.Sprintf("ConnectTimeout=%d", timeout),
		"-o", "IdentitiesOnly=yes",
		"-o", "StrictHostKeyChecking=accept-new",
		"-i", opts.KeyPath,
		opts.Host,
	}

	cmd := exec.CommandContext(ctx, "ssh", args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	runErr := cmd.Run()

	result := TestConnectionResult{
		Output: strings.TrimSpace(buf.String()),
	}

	if cmd.ProcessState != nil {
		result.ExitCode = cmd.ProcessState.ExitCode()
	}

	if runErr == nil {
		result.Success = true
		return result, nil
	}

	// Special case: GitHub returns exit 1 but the message indicates success.
	lower := strings.ToLower(result.Output)
	if strings.Contains(lower, "successfully authenticated") {
		result.Success = true
		return result, nil
	}

	return result, nil
}
