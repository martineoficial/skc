package sshconfig

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// --- parseBlocks / splitDirective ---

func TestParseBlocks_Empty(t *testing.T) {
	got := parseBlocks(nil)
	if len(got) != 0 {
		t.Fatalf("expected 0 blocks, got %d: %+v", len(got), got)
	}
}

func TestParseBlocks_NoHostDirective(t *testing.T) {
	lines := []string{
		"# just a comment",
		"IdentityFile ~/.ssh/id_orphan",
		"",
	}
	got := parseBlocks(lines)
	if len(got) != 0 {
		t.Fatalf("expected 0 blocks, got %d: %+v", len(got), got)
	}
}

func TestParseBlocks_SingleBlock(t *testing.T) {
	lines := []string{
		"Host github.com",
		"    HostName github.com",
		"    User git",
		"    IdentityFile ~/.ssh/id_ed25519",
	}
	got := parseBlocks(lines)
	want := []HostBlock{
		{Pattern: "github.com", IdentityFile: "~/.ssh/id_ed25519", StartLine: 0, EndLine: 4},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseBlocks_TwoBlocks(t *testing.T) {
	lines := []string{
		"Host github-personal",
		"    HostName github.com",
		"    IdentityFile ~/.ssh/id_personal",
		"",
		"Host github-work",
		"    HostName github.com",
		"    IdentityFile ~/.ssh/id_work",
	}
	got := parseBlocks(lines)
	want := []HostBlock{
		{Pattern: "github-personal", IdentityFile: "~/.ssh/id_personal", StartLine: 0, EndLine: 4},
		{Pattern: "github-work", IdentityFile: "~/.ssh/id_work", StartLine: 4, EndLine: 7},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseBlocks_BlockWithoutIdentityFile(t *testing.T) {
	lines := []string{
		"Host example",
		"    HostName example.com",
		"    User admin",
	}
	got := parseBlocks(lines)
	want := []HostBlock{
		{Pattern: "example", IdentityFile: "", StartLine: 0, EndLine: 3},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseBlocks_MultipleIdentityFiles(t *testing.T) {
	lines := []string{
		"Host multi",
		"    IdentityFile ~/.ssh/id_a",
		"    IdentityFile ~/.ssh/id_b",
		"    IdentityFile ~/.ssh/id_c",
	}
	got := parseBlocks(lines)
	want := []HostBlock{
		{Pattern: "multi", IdentityFile: "~/.ssh/id_a", StartLine: 0, EndLine: 4},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseBlocks_Comments(t *testing.T) {
	lines := []string{
		"# leading comment",
		"Host commented",
		"    # this is a full-line comment",
		"    IdentityFile ~/.ssh/id_x # inline comment",
		"",
		"# another comment",
	}
	got := parseBlocks(lines)
	want := []HostBlock{
		{Pattern: "commented", IdentityFile: "~/.ssh/id_x", StartLine: 1, EndLine: 6},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseBlocks_GlobalDirectivesIgnored(t *testing.T) {
	lines := []string{
		"IdentityFile ~/.ssh/id_global",
		"Host example",
		"    IdentityFile ~/.ssh/id_example",
	}
	got := parseBlocks(lines)
	want := []HostBlock{
		{Pattern: "example", IdentityFile: "~/.ssh/id_example", StartLine: 1, EndLine: 3},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseBlocks_CaseInsensitive(t *testing.T) {
	lines := []string{
		"HOST example",
		"    identityfile ~/.ssh/id_lower",
	}
	got := parseBlocks(lines)
	want := []HostBlock{
		{Pattern: "example", IdentityFile: "~/.ssh/id_lower", StartLine: 0, EndLine: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseBlocks_MultiplePatterns(t *testing.T) {
	lines := []string{
		"Host github.com gh",
		"    IdentityFile ~/.ssh/id_gh",
	}
	got := parseBlocks(lines)
	want := []HostBlock{
		{Pattern: "github.com gh", IdentityFile: "~/.ssh/id_gh", StartLine: 0, EndLine: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseBlocks_HostOnly(t *testing.T) {
	lines := []string{
		"Host empty",
		"Host next",
		"    IdentityFile ~/.ssh/id_next",
	}
	got := parseBlocks(lines)
	want := []HostBlock{
		{Pattern: "empty", IdentityFile: "", StartLine: 0, EndLine: 1},
		{Pattern: "next", IdentityFile: "~/.ssh/id_next", StartLine: 1, EndLine: 3},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestSplitDirective(t *testing.T) {
	cases := []struct {
		in      string
		wantKey string
		wantVal string
	}{
		{"Host github.com", "Host", "github.com"},
		{"  IdentityFile   ~/.ssh/id_x  ", "IdentityFile", "~/.ssh/id_x"},
		{"# comment only", "", ""},
		{"", "", ""},
		{"IdentityFile ~/.ssh/id_x # trailing", "IdentityFile", "~/.ssh/id_x"},
		{"IdentityFile", "IdentityFile", ""},
		{"IdentityFile    ~/.ssh/id_x", "IdentityFile", "~/.ssh/id_x"},
		{"   IdentityFile   ", "IdentityFile", ""},
		{"\tIdentityFile\t~/.ssh/id_x", "IdentityFile", "~/.ssh/id_x"},
	}
	for _, c := range cases {
		k, v := splitDirective(c.in)
		if k != c.wantKey || v != c.wantVal {
			t.Errorf("splitDirective(%q) = (%q, %q), want (%q, %q)",
				c.in, k, v, c.wantKey, c.wantVal)
		}
	}
}

// --- Path / Read ---

func TestPath_UsesHomeDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	got, err := Path()
	if err != nil {
		t.Fatalf("Path() error: %v", err)
	}
	want := filepath.Join(home, ".ssh", "config")
	if got != want {
		t.Fatalf("Path() = %q, want %q", got, want)
	}
}

func TestRead_MissingFileReturnsEmptyConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	cfg, err := Read()
	if err != nil {
		t.Fatalf("Read() error: %v", err)
	}
	if cfg == nil {
		t.Fatal("Read() returned nil Config")
	}
	if cfg.Path == "" {
		t.Fatal("cfg.Path is empty")
	}
	if len(cfg.Lines) != 0 {
		t.Fatalf("expected 0 lines, got %d", len(cfg.Lines))
	}
	if len(cfg.Blocks) != 0 {
		t.Fatalf("expected 0 blocks, got %d", len(cfg.Blocks))
	}
}

func TestRead_ParsesFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	sshDir := filepath.Join(home, ".ssh")
	if err := os.MkdirAll(sshDir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	content := "Host github.com\n    IdentityFile ~/.ssh/id_ed25519\n"
	if err := os.WriteFile(filepath.Join(sshDir, "config"), []byte(content), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	cfg, err := Read()
	if err != nil {
		t.Fatalf("Read() error: %v", err)
	}
	if len(cfg.Lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %+v", len(cfg.Lines), cfg.Lines)
	}
	if len(cfg.Blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(cfg.Blocks))
	}
	b := cfg.Blocks[0]
	if b.Pattern != "github.com" {
		t.Fatalf("Pattern = %q, want github.com", b.Pattern)
	}
	if b.IdentityFile != "~/.ssh/id_ed25519" {
		t.Fatalf("IdentityFile = %q", b.IdentityFile)
	}
}

func TestRead_PermissionDenied(t *testing.T) {
	// Not easily portable across environments: skip in short mode.
	if testing.Short() {
		t.Skip("skipping permission test in short mode")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)

	sshDir := filepath.Join(home, ".ssh")
	if err := os.MkdirAll(sshDir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	cfgPath := filepath.Join(sshDir, "config")
	if err := os.WriteFile(cfgPath, []byte("Host x\n"), 0o000); err != nil {
		t.Fatalf("write: %v", err)
	}
	// Restore mode so TempDir cleanup can remove it.
	t.Cleanup(func() { _ = os.Chmod(cfgPath, 0o600) })

	if os.Geteuid() == 0 {
		t.Skip("root bypasses permissions")
	}

	if _, err := Read(); err == nil {
		t.Fatal("expected error reading unreadable config, got nil")
	}
}
