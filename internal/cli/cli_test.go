package cli

import (
	"io"
	"strings"
	"testing"

	"github.com/martineoficial/skc/internal/sshkey"
	"github.com/martineoficial/skc/internal/ui"
)

func TestKeyTypeDefaultFile(t *testing.T) {
	cases := map[string]string{
		"ed25519": "id_ed25519",
		"rsa":     "id_rsa",
		"ecdsa":   "id_ecdsa",
	}
	for k, want := range cases {
		if got := keyTypeDefaultFile[k]; got != want {
			t.Errorf("keyTypeDefaultFile[%q] = %q, want %q", k, got, want)
		}
	}
}

func TestKeyTypeOptions(t *testing.T) {
	if len(keyTypeOptions) != 3 {
		t.Fatalf("got %d options, want 3", len(keyTypeOptions))
	}
	want := []string{"ed25519", "rsa", "ecdsa"}
	for i, w := range want {
		if keyTypeOptions[i] != w {
			t.Errorf("option[%d] = %q, want %q", i, keyTypeOptions[i], w)
		}
	}
}

func TestExpandHome_NoTilde(t *testing.T) {
	got, err := expandHome("/absolute/path")
	if err != nil {
		t.Fatalf("expandHome: %v", err)
	}
	if got != "/absolute/path" {
		t.Fatalf("got %q", got)
	}
}

func TestExpandHome_WithTilde(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	got, err := expandHome("~/sub/dir")
	if err != nil {
		t.Fatalf("expandHome: %v", err)
	}
	want := home + "/sub/dir"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFlagUsage_HelpFlag(t *testing.T) {
	var out strings.Builder
	usage := flagUsage(&out, "list", []string{"-h"})
	usage()
	s := out.String()
	if !strings.Contains(s, "Usage: skc list") {
		t.Fatalf("missing usage: %q", s)
	}
}

func TestFlagUsage_BogusFlag(t *testing.T) {
	var out strings.Builder
	usage := flagUsage(&out, "list", []string{"--bogus"})
	usage()
	s := out.String()
	if !strings.Contains(s, "Usage: skc list [-h]") {
		t.Fatalf("missing short usage: %q", s)
	}
	if strings.Contains(s, "List existing private keys") {
		t.Fatalf("should not show detailed help: %q", s)
	}
}

func TestChangeAction_String(t *testing.T) {
	if got := actionChangeComment.String(); got != "comment" {
		t.Errorf("comment = %q", got)
	}
	if got := actionChangePassphrase.String(); got != "passphrase" {
		t.Errorf("passphrase = %q", got)
	}
}

func TestSelectKey_Single(t *testing.T) {
	p := ui.NewPrompter(strings.NewReader(""), io.Discard)
	keys := []sshkey.KeyInfo{{Path: "/k", Format: "OPENSSH", Algorithm: "ed25519"}}
	got, err := selectKey(p, keys)
	if err != nil {
		t.Fatalf("selectKey: %v", err)
	}
	if got.Path != "/k" {
		t.Fatalf("got %q", got.Path)
	}
}
