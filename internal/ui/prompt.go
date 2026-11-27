// Package ui provides interactive prompts for the skc CLI.
package ui

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Prompter holds the input/output streams and a shared buffered reader.
// A single Prompter must be used for all questions in one session, otherwise
// buffered data may be lost between reads.
type Prompter struct {
	in  *bufio.Reader
	out io.Writer
}

// NewPrompter creates a Prompter reading from in and writing to out.
func NewPrompter(in io.Reader, out io.Writer) *Prompter {
	return &Prompter{in: bufio.NewReader(in), out: out}
}

// Writer returns the underlying writer used by the Prompter.
func (p *Prompter) Writer() io.Writer {
	return p.out
}

// AskString prompts for a free-form string. Empty input returns defaultValue.
func (p *Prompter) AskString(label, defaultValue string) (string, error) {
	if defaultValue != "" {
		fmt.Fprintf(p.out, "%s [%s]: ", label, defaultValue)
	} else {
		fmt.Fprintf(p.out, "%s: ", label)
	}

	line, err := p.readLine()
	if err != nil {
		return "", err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return defaultValue, nil
	}
	return line, nil
}

// AskYesNo prompts for a yes/no answer. Empty input returns defaultYes.
func (p *Prompter) AskYesNo(label string, defaultYes bool) (bool, error) {
	hint := "y/N"
	if defaultYes {
		hint = "Y/n"
	}
	fmt.Fprintf(p.out, "%s [%s]: ", label, hint)

	line, err := p.readLine()
	if err != nil {
		return false, err
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "":
		return defaultYes, nil
	case "y", "yes":
		return true, nil
	case "n", "no":
		return false, nil
	default:
		return false, fmt.Errorf("invalid answer %q (expected y or n)", line)
	}
}

// AskChoice displays numbered options and returns the zero-based index of the
// selected one. Empty input selects the first option.
func (p *Prompter) AskChoice(label string, options []string) (int, error) {
	if len(options) == 0 {
		return 0, errors.New("AskChoice: no options provided")
	}

	if label != "" {
		fmt.Fprintln(p.out, label)
	}
	for i, opt := range options {
		fmt.Fprintf(p.out, "  %d) %s\n", i+1, opt)
	}
	fmt.Fprint(p.out, "Choice [1]: ")

	line, err := p.readLine()
	if err != nil {
		return 0, err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return 0, nil
	}

	n, err := strconv.Atoi(line)
	if err != nil || n < 1 || n > len(options) {
		return 0, fmt.Errorf("invalid choice %q (expected 1-%d)", line, len(options))
	}
	return n - 1, nil
}

// readLine reads a single line from the shared reader. A final line without
// a trailing newline is returned normally; io.EOF is returned only when
// there is no data left.
func (p *Prompter) readLine() (string, error) {
	line, err := p.in.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}
