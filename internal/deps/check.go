// Package deps checks for external tools required or optionally used by skc.
package deps

import (
	"os/exec"
)

// Status represents the availability of an external tool.
type Status int

const (
	// NotFound means the tool is not present in PATH.
	NotFound Status = iota
	// Found means the tool is present in PATH.
	Found
)

// String returns a human-readable representation of the status.
func (s Status) String() string {
	switch s {
	case Found:
		return "found"
	default:
		return "not found"
	}
}

// Result holds the detection outcome for every tool skc cares about.
type Result struct {
	SSHKeygen Status // required to create/modify keys
	SSH       Status // required to test connections
	Git       Status // optional, used for identity sync
}

// RequiredOK reports whether all mandatory tools are available.
func (r Result) RequiredOK() bool {
	return r.SSHKeygen == Found && r.SSH == Found
}

// Check inspects the PATH for ssh-keygen, ssh and git.
func Check() Result {
	return Result{
		SSHKeygen: lookup("ssh-keygen"),
		SSH:       lookup("ssh"),
		Git:       lookup("git"),
	}
}

func lookup(name string) Status {
	if _, err := exec.LookPath(name); err != nil {
		return NotFound
	}
	return Found
}
