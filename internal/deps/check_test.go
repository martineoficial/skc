package deps

import (
	"os"
	"os/exec"
	"testing"
)

func TestCheck_FindsGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not in PATH")
	}
	r := Check()
	if r.Git != Found {
		t.Fatalf("Git = %v, want Found", r.Git)
	}
}

func TestCheck_NoTools(t *testing.T) {
	orig := os.Getenv("PATH")
	t.Setenv("PATH", "")
	r := Check()
	if r.SSHKeygen != NotFound {
		t.Fatalf("SSHKeygen = %v, want NotFound", r.SSHKeygen)
	}
	if r.SSH != NotFound {
		t.Fatalf("SSH = %v, want NotFound", r.SSH)
	}
	if r.Git != NotFound {
		t.Fatalf("Git = %v, want NotFound", r.Git)
	}
	if r.RequiredOK() {
		t.Fatal("RequiredOK = true with empty PATH")
	}
	_ = orig
}

func TestStatus_String(t *testing.T) {
	if got := Found.String(); got != "found" {
		t.Errorf("Found.String() = %q", got)
	}
	if got := NotFound.String(); got != "not found" {
		t.Errorf("NotFound.String() = %q", got)
	}
}
