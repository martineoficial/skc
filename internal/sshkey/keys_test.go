package sshkey

import (
	"os"
	"path/filepath"
	"testing"
)

// setupFakeHome creates a temporary home with a ~/.ssh directory and
// points HOME at it. Returns the path to the fake home.
func setupFakeHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	return home
}

func TestSSHDirPath_UsesHomeDir(t *testing.T) {
	home := setupFakeHome(t)
	got, err := SSHDirPath()
	if err != nil {
		t.Fatalf("SSHDirPath: %v", err)
	}
	want := filepath.Join(home, ".ssh")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestEnsureSSHDir_CreatesWith0700(t *testing.T) {
	home := setupFakeHome(t)
	dir, err := EnsureSSHDir()
	if err != nil {
		t.Fatalf("EnsureSSHDir: %v", err)
	}
	want := filepath.Join(home, ".ssh")
	if dir != want {
		t.Fatalf("got %q, want %q", dir, want)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("expected directory")
	}
	if info.Mode().Perm() != 0o700 {
		t.Fatalf("perm = %o, want 0700", info.Mode().Perm())
	}
}

func TestEnsureSSHDir_Idempotent(t *testing.T) {
	setupFakeHome(t)
	if _, err := EnsureSSHDir(); err != nil {
		t.Fatalf("first: %v", err)
	}
	if _, err := EnsureSSHDir(); err != nil {
		t.Fatalf("second: %v", err)
	}
}

func TestEnsureSSHDir_RejectsFileAtPath(t *testing.T) {
	home := setupFakeHome(t)
	if err := os.WriteFile(filepath.Join(home, ".ssh"), []byte("x"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := EnsureSSHDir(); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestStat_Missing(t *testing.T) {
	setupFakeHome(t)
	dir, status, err := Stat()
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if status != DirMissing {
		t.Fatalf("status = %v, want DirMissing", status)
	}
	if dir == "" {
		t.Fatal("dir empty")
	}
}

func TestStat_Exists(t *testing.T) {
	setupFakeHome(t)
	if _, err := EnsureSSHDir(); err != nil {
		t.Fatalf("EnsureSSHDir: %v", err)
	}
	_, status, err := Stat()
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if status != DirExists {
		t.Fatalf("status = %v, want DirExists", status)
	}
}

func TestStat_Invalid(t *testing.T) {
	home := setupFakeHome(t)
	if err := os.WriteFile(filepath.Join(home, ".ssh"), []byte("x"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, status, err := Stat()
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if status != DirInvalid {
		t.Fatalf("status = %v, want DirInvalid", status)
	}
}

func TestDirStatus_String(t *testing.T) {
	cases := map[DirStatus]string{
		DirMissing: "missing",
		DirExists:  "exists",
		DirInvalid: "exists but is not a directory",
	}
	for s, want := range cases {
		if got := s.String(); got != want {
			t.Errorf("%d.String() = %q, want %q", s, got, want)
		}
	}
}

func TestListPrivateKeys_EmptyDir(t *testing.T) {
	setupFakeHome(t)
	if _, err := EnsureSSHDir(); err != nil {
		t.Fatalf("EnsureSSHDir: %v", err)
	}
	keys, err := ListPrivateKeys()
	if err != nil {
		t.Fatalf("ListPrivateKeys: %v", err)
	}
	if len(keys) != 0 {
		t.Fatalf("got %d keys, want 0", len(keys))
	}
}

func TestListPrivateKeys_NoSSHDir(t *testing.T) {
	setupFakeHome(t)
	keys, err := ListPrivateKeys()
	if err != nil {
		t.Fatalf("ListPrivateKeys: %v", err)
	}
	if len(keys) != 0 {
		t.Fatalf("got %d keys, want 0", len(keys))
	}
}

func TestListPrivateKeys_FindsEd25519(t *testing.T) {
	home := setupFakeHome(t)
	sshDir := filepath.Join(home, ".ssh")
	if err := os.MkdirAll(sshDir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	priv := "-----BEGIN OPENSSH PRIVATE KEY-----\nfake\n-----END OPENSSH PRIVATE KEY-----\n"
	pub := "ssh-ed25519 AAAAfake test@host\n"
	if err := os.WriteFile(filepath.Join(sshDir, "id_ed25519"), []byte(priv), 0o600); err != nil {
		t.Fatalf("write priv: %v", err)
	}
	if err := os.WriteFile(filepath.Join(sshDir, "id_ed25519.pub"), []byte(pub), 0o644); err != nil {
		t.Fatalf("write pub: %v", err)
	}

	keys, err := ListPrivateKeys()
	if err != nil {
		t.Fatalf("ListPrivateKeys: %v", err)
	}
	if len(keys) != 1 {
		t.Fatalf("got %d keys, want 1", len(keys))
	}
	k := keys[0]
	if k.Format != "OPENSSH" {
		t.Errorf("Format = %q, want OPENSSH", k.Format)
	}
	if k.Algorithm != "ed25519" {
		t.Errorf("Algorithm = %q, want ed25519", k.Algorithm)
	}
}

func TestListPrivateKeys_SortedByPath(t *testing.T) {
	home := setupFakeHome(t)
	sshDir := filepath.Join(home, ".ssh")
	if err := os.MkdirAll(sshDir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	content := "-----BEGIN OPENSSH PRIVATE KEY-----\nfake\n"
	for _, name := range []string{"id_zzz", "id_aaa", "id_mmm"} {
		if err := os.WriteFile(filepath.Join(sshDir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	keys, err := ListPrivateKeys()
	if err != nil {
		t.Fatalf("ListPrivateKeys: %v", err)
	}
	if len(keys) != 3 {
		t.Fatalf("got %d keys, want 3", len(keys))
	}
	if keys[0].Path > keys[1].Path || keys[1].Path > keys[2].Path {
		t.Fatalf("not sorted: %v", keys)
	}
}

func TestListPrivateKeys_IgnoresNonKeys(t *testing.T) {
	home := setupFakeHome(t)
	sshDir := filepath.Join(home, ".ssh")
	if err := os.MkdirAll(sshDir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	files := map[string]string{
		"id_real":         "-----BEGIN OPENSSH PRIVATE KEY-----\nfake\n",
		"id_real.pub":     "ssh-ed25519 AAAAfake x\n",
		"known_hosts":     "host ssh-ed25519 AAAA\n",
		"config":          "Host x\n",
		"authorized_keys": "ssh-ed25519 AAAA\n",
		"notes.txt":       "not a key\n",
		"cert.pem":        "-----BEGIN CERTIFICATE-----\nfake\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(sshDir, name), []byte(body), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	keys, err := ListPrivateKeys()
	if err != nil {
		t.Fatalf("ListPrivateKeys: %v", err)
	}
	if len(keys) != 1 {
		t.Fatalf("got %d keys, want 1: %+v", len(keys), keys)
	}
	if filepath.Base(keys[0].Path) != "id_real" {
		t.Fatalf("got %q, want id_real", keys[0].Path)
	}
}

func TestDetectPrivateKey(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]struct {
		content string
		format  string
		ok      bool
	}{
		"openssh": {"-----BEGIN OPENSSH PRIVATE KEY-----\nfake\n", "OPENSSH", true},
		"rsa":     {"-----BEGIN RSA PRIVATE KEY-----\nfake\n", "RSA", true},
		"ec":      {"-----BEGIN EC PRIVATE KEY-----\nfake\n", "EC", true},
		"dsa":     {"-----BEGIN DSA PRIVATE KEY-----\nfake\n", "DSA", true},
		"cert":    {"-----BEGIN CERTIFICATE-----\nfake\n", "", false},
		"public":  {"-----BEGIN PUBLIC KEY-----\nfake\n", "", false},
		"plain":   {"not a key\n", "", false},
		"empty":   {"", "", false},
	}
	for name, c := range cases {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(c.content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		format, ok := detectPrivateKey(path)
		if ok != c.ok {
			t.Errorf("%s: ok = %v, want %v", name, ok, c.ok)
		}
		if format != c.format {
			t.Errorf("%s: format = %q, want %q", name, format, c.format)
		}
	}
}

func TestDetectAlgorithm(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"ssh-ed25519 AAAAfake x\n":                        "ed25519",
		"ssh-rsa AAAAfake x\n":                            "rsa",
		"ecdsa-sha2-nistp256 AAAAfake x\n":                "ecdsa",
		"ssh-dss AAAAfake x\n":                            "dsa",
		"sk-ssh-ed25519@openssh.com AAAAfake x\n":         "sk-ed25519",
		"sk-ecdsa-sha2-nistp256@openssh.com AAAAfake x\n": "sk-ecdsa",
		"unknown AAAA x\n":                                "unknown",
	}
	for content, want := range cases {
		path := filepath.Join(dir, "k.pub")
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
		if got := detectAlgorithm(path); got != want {
			t.Errorf("detectAlgorithm(%q) = %q, want %q", content, got, want)
		}
	}

	// Missing file → unknown
	if got := detectAlgorithm(filepath.Join(dir, "missing")); got != "unknown" {
		t.Errorf("missing file: got %q, want unknown", got)
	}
}

func TestExpandPath(t *testing.T) {
	home := setupFakeHome(t)
	gotTilde, err := ExpandPath("~")
	if err != nil {
		t.Fatalf("ExpandPath(~): %v", err)
	}
	if gotTilde != home {
		t.Fatalf("got %q, want %q", gotTilde, home)
	}

	gotSub, err := ExpandPath("~/.ssh/id_ed25519")
	if err != nil {
		t.Fatalf("ExpandPath(~/.ssh/id_ed25519): %v", err)
	}
	wantSub := filepath.Join(home, ".ssh", "id_ed25519")
	if gotSub != wantSub {
		t.Fatalf("got %q, want %q", gotSub, wantSub)
	}

	absPath := "/tmp/custom_key"
	gotAbs, err := ExpandPath(absPath)
	if err != nil {
		t.Fatalf("ExpandPath(%q): %v", absPath, err)
	}
	if gotAbs != absPath {
		t.Fatalf("got %q, want %q", gotAbs, absPath)
	}
}

func TestReadPublicKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "k.pub")
	body := "ssh-ed25519 AAAA test@host\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := ReadPublicKey(path)
	if err != nil {
		t.Fatalf("ReadPublicKey: %v", err)
	}
	if got != "ssh-ed25519 AAAA test@host" {
		t.Fatalf("got %q", got)
	}
}

func TestReadPublicKey_Missing(t *testing.T) {
	_, err := ReadPublicKey(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestFilePermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	perm, err := FilePermissions(path)
	if err != nil {
		t.Fatalf("FilePermissions: %v", err)
	}
	if perm != "600" {
		t.Fatalf("got %q, want 600", perm)
	}
}

func TestFilePermissions_Missing(t *testing.T) {
	_, err := FilePermissions(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestReadPublicKeyEmail(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name    string
		content string
		want    string
	}{
		{"plain email", "ssh-ed25519 AAAA user@example.com\n", "user@example.com"},
		{"display name and email", "ssh-ed25519 AAAA Diana <diana@example.com>\n", "diana@example.com"},
		{"tabs around fields", "ssh-rsa\tAAAA\twork@company.org\n", "work@company.org"},
		{"non-email comment", "ssh-ed25519 AAAA laptop-work\n", ""},
		{"no comment", "ssh-ed25519 AAAA\n", ""},
		{"invalid email", "ssh-ed25519 AAAA @invalid\n", ""},
		{"empty file", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(dir, "k.pub")
			if err := os.WriteFile(path, []byte(tc.content), 0o644); err != nil {
				t.Fatalf("write: %v", err)
			}
			if got := ReadPublicKeyEmail(path); got != tc.want {
				t.Errorf("ReadPublicKeyEmail() = %q, want %q", got, tc.want)
			}
		})
	}

	if got := ReadPublicKeyEmail(filepath.Join(dir, "missing.pub")); got != "" {
		t.Errorf("missing file: got %q, want empty", got)
	}
}
