// Package sshconfig reads and writes the user's ~/.ssh/config file.
package sshconfig

// HostBlock represents a single "Host <pattern>" section of the SSH config.
type HostBlock struct {
	// Pattern is the value after "Host " on the header line (may contain
	// multiple space-separated patterns, e.g. "github.com gh").
	Pattern string
	// HostName is the value of the HostName directive, or "" if absent.
	HostName string
	// User is the value of the User directive, or "" if absent.
	User string
	// IdentityFile is the value of the first IdentityFile directive found
	// in this block, or "" if none is present.
	IdentityFile string
	// StartLine is the zero-based index in Config.Lines where this block
	// starts (the "Host ..." line).
	StartLine int
	// EndLine is the zero-based index of the line after the block ends
	// (exclusive). Equal to StartLine+1 if the block has no directives.
	EndLine int
}

// Config represents a parsed SSH config file, preserving the raw lines so
// that writing back only requires editing specific line ranges.
type Config struct {
	// Path is the absolute path to the config file.
	Path string
	// Lines holds every line of the original file, including blanks and
	// comments, so that we can rewrite it faithfully.
	Lines []string
	// Blocks holds the parsed Host blocks in file order.
	Blocks []HostBlock
}
