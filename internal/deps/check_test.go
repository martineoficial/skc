package deps

import (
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
}

func TestResult_RequiredOK(t *testing.T) {
	tests := []struct {
		name string
		r    Result
		want bool
	}{
		{"all found", Result{SSHKeygen: Found, SSH: Found, Git: Found}, true},
		{"git optional", Result{SSHKeygen: Found, SSH: Found, Git: NotFound}, true},
		{"missing ssh-keygen", Result{SSHKeygen: NotFound, SSH: Found, Git: Found}, false},
		{"missing ssh", Result{SSHKeygen: Found, SSH: NotFound, Git: Found}, false},
		{"none found", Result{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.RequiredOK(); got != tt.want {
				t.Errorf("RequiredOK() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStatus_String(t *testing.T) {
	if got := Found.String(); got != "found" {
		t.Errorf("Found.String() = %q", got)
	}
	if got := NotFound.String(); got != "not found" {
		t.Errorf("NotFound.String() = %q", got)
	}
}
