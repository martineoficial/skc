package ui

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

// helper: build a Prompter reading from input and writing to a buffer.
func newTestPrompter(input string) (*Prompter, *bytes.Buffer) {
	var out bytes.Buffer
	return NewPrompter(strings.NewReader(input), &out), &out
}

// --- AskString ---

func TestAskString_WithInput(t *testing.T) {
	p, out := newTestPrompter("Diana\n")
	got, err := p.AskString("Name", "anonymous")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Diana" {
		t.Fatalf("got %q, want Diana", got)
	}
	if !strings.Contains(out.String(), "Name [anonymous]:") {
		t.Fatalf("prompt not printed: %q", out.String())
	}
}

func TestAskString_EmptyUsesDefault(t *testing.T) {
	p, _ := newTestPrompter("\n")
	got, err := p.AskString("Name", "anonymous")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "anonymous" {
		t.Fatalf("got %q, want anonymous", got)
	}
}

func TestAskString_WhitespaceOnlyUsesDefault(t *testing.T) {
	p, _ := newTestPrompter("   \n")
	got, err := p.AskString("Name", "anonymous")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "anonymous" {
		t.Fatalf("got %q, want anonymous", got)
	}
}

func TestAskString_NoDefault(t *testing.T) {
	p, out := newTestPrompter("value\n")
	got, err := p.AskString("Key", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "value" {
		t.Fatalf("got %q, want value", got)
	}
	if strings.Contains(out.String(), "[]") {
		t.Fatalf("prompt should not contain empty default: %q", out.String())
	}
}

func TestAskString_TrimsWhitespace(t *testing.T) {
	p, _ := newTestPrompter("   Diana   \n")
	got, err := p.AskString("Name", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "Diana" {
		t.Fatalf("got %q, want Diana", got)
	}
}

func TestAskString_EOF(t *testing.T) {
	p, _ := newTestPrompter("")
	_, err := p.AskString("Name", "x")
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected io.EOF, got %v", err)
	}
}

// --- AskYesNo ---

func TestAskYesNo_Accepts(t *testing.T) {
	cases := []string{"y\n", "yes\n", "Y\n", "YES\n", "Yes\n", "  y  \n"}
	for _, in := range cases {
		p, _ := newTestPrompter(in)
		got, err := p.AskYesNo("Continue?", false)
		if err != nil {
			t.Fatalf("input %q: unexpected error: %v", in, err)
		}
		if !got {
			t.Fatalf("input %q: got false, want true", in)
		}
	}
}

func TestAskYesNo_Rejects(t *testing.T) {
	cases := []string{"n\n", "no\n", "N\n", "NO\n", "No\n", "  n  \n"}
	for _, in := range cases {
		p, _ := newTestPrompter(in)
		got, err := p.AskYesNo("Continue?", true)
		if err != nil {
			t.Fatalf("input %q: unexpected error: %v", in, err)
		}
		if got {
			t.Fatalf("input %q: got true, want false", in)
		}
	}
}

func TestAskYesNo_EmptyUsesDefaultYes(t *testing.T) {
	p, _ := newTestPrompter("\n")
	got, err := p.AskYesNo("Continue?", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got {
		t.Fatalf("got false, want true")
	}
}

func TestAskYesNo_EmptyUsesDefaultNo(t *testing.T) {
	p, _ := newTestPrompter("\n")
	got, err := p.AskYesNo("Continue?", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got {
		t.Fatalf("got true, want false")
	}
}

func TestAskYesNo_Invalid(t *testing.T) {
	p, _ := newTestPrompter("maybe\n")
	_, err := p.AskYesNo("Continue?", true)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "invalid answer") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAskYesNo_EOF(t *testing.T) {
	p, _ := newTestPrompter("")
	_, err := p.AskYesNo("Continue?", true)
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected io.EOF, got %v", err)
	}
}

func TestAskYesNo_PromptHint(t *testing.T) {
	p, out := newTestPrompter("\n")
	_, _ = p.AskYesNo("Continue?", true)
	if !strings.Contains(out.String(), "[Y/n]") {
		t.Fatalf("prompt should show [Y/n]: %q", out.String())
	}

	p, out = newTestPrompter("\n")
	_, _ = p.AskYesNo("Continue?", false)
	if !strings.Contains(out.String(), "[y/N]") {
		t.Fatalf("prompt should show [y/N]: %q", out.String())
	}
}

// --- AskChoice ---

func TestAskChoice_ValidChoice(t *testing.T) {
	p, _ := newTestPrompter("2\n")
	idx, err := p.AskChoice("Pick:", []string{"a", "b", "c"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if idx != 1 {
		t.Fatalf("got %d, want 1", idx)
	}
}

func TestAskChoice_FirstAndLast(t *testing.T) {
	p, _ := newTestPrompter("1\n")
	idx, err := p.AskChoice("Pick:", []string{"a", "b", "c"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if idx != 0 {
		t.Fatalf("got %d, want 0", idx)
	}

	p, _ = newTestPrompter("3\n")
	idx, err = p.AskChoice("Pick:", []string{"a", "b", "c"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if idx != 2 {
		t.Fatalf("got %d, want 2", idx)
	}
}

func TestAskChoice_TrimsWhitespace(t *testing.T) {
	p, _ := newTestPrompter("  2  \n")
	idx, err := p.AskChoice("Pick:", []string{"a", "b", "c"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if idx != 1 {
		t.Fatalf("got %d, want 1", idx)
	}
}

func TestAskChoice_EmptyUsesFirst(t *testing.T) {
	p, _ := newTestPrompter("\n")
	idx, err := p.AskChoice("Pick:", []string{"a", "b"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if idx != 0 {
		t.Fatalf("got %d, want 0", idx)
	}
}

func TestAskChoice_OutOfRange(t *testing.T) {
	for _, in := range []string{"0\n", "4\n", "-1\n"} {
		p, _ := newTestPrompter(in)
		_, err := p.AskChoice("Pick:", []string{"a", "b", "c"})
		if err == nil {
			t.Fatalf("input %q: expected error, got nil", in)
		}
		if !strings.Contains(err.Error(), "invalid choice") {
			t.Fatalf("input %q: unexpected error: %v", in, err)
		}
	}
}

func TestAskChoice_NonNumeric(t *testing.T) {
	p, _ := newTestPrompter("abc\n")
	_, err := p.AskChoice("Pick:", []string{"a", "b"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "invalid choice") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAskChoice_EmptyOptions(t *testing.T) {
	p, _ := newTestPrompter("")
	_, err := p.AskChoice("Pick:", []string{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "no options") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAskChoice_EOF(t *testing.T) {
	p, _ := newTestPrompter("")
	_, err := p.AskChoice("Pick:", []string{"a"})
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected io.EOF, got %v", err)
	}
}

func TestAskChoice_PrintsOptions(t *testing.T) {
	p, out := newTestPrompter("1\n")
	_, _ = p.AskChoice("Pick:", []string{"alpha", "beta"})
	s := out.String()
	for _, want := range []string{"Pick:", "1) alpha", "2) beta", "Choice [1]:"} {
		if !strings.Contains(s, want) {
			t.Fatalf("output missing %q: %q", want, s)
		}
	}
}

func TestAskChoice_EmptyLabelOmitted(t *testing.T) {
	p, out := newTestPrompter("1\n")
	_, _ = p.AskChoice("", []string{"alpha"})
	if strings.HasPrefix(out.String(), "\n") {
		t.Fatalf("empty label should not print a blank line: %q", out.String())
	}
	if !strings.HasPrefix(out.String(), "  1) alpha") {
		t.Fatalf("output should start with the first option: %q", out.String())
	}
}

// --- readLine / Writer ---

func TestReadLine_NormalizesCRLF(t *testing.T) {
	p, _ := newTestPrompter("hello\r\n")
	line, err := p.readLine()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if line != "hello" {
		t.Fatalf("got %q, want hello", line)
	}
}

func TestReadLine_NoTrailingNewline(t *testing.T) {
	p, _ := newTestPrompter("last")
	line, err := p.readLine()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if line != "last" {
		t.Fatalf("got %q, want last", line)
	}

	// Next read should return EOF.
	_, err = p.readLine()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected io.EOF, got %v", err)
	}
}

func TestWriter_ReturnsSame(t *testing.T) {
	var buf bytes.Buffer
	p := NewPrompter(strings.NewReader(""), &buf)
	if p.Writer() != &buf {
		t.Fatal("Writer() did not return the same io.Writer passed to NewPrompter")
	}
}

// --- shared reader behavior ---

func TestSharedReaderAcrossPrompts(t *testing.T) {
	// Ensures the Prompter reuses the same buffered reader across calls
	// (regression test for the "EOF on second prompt" bug).
	p, _ := newTestPrompter("Alice\ny\n2\n")

	name, err := p.AskString("Name", "")
	if err != nil {
		t.Fatalf("AskString: %v", err)
	}
	if name != "Alice" {
		t.Fatalf("name = %q", name)
	}

	ok, err := p.AskYesNo("Continue?", false)
	if err != nil {
		t.Fatalf("AskYesNo: %v", err)
	}
	if !ok {
		t.Fatal("AskYesNo = false, want true")
	}

	idx, err := p.AskChoice("Pick:", []string{"a", "b", "c"})
	if err != nil {
		t.Fatalf("AskChoice: %v", err)
	}
	if idx != 1 {
		t.Fatalf("idx = %d, want 1", idx)
	}
}
