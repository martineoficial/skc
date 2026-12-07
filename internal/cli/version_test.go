package cli

import (
	"bytes"
	"runtime/debug"
	"strings"
	"testing"
)

func TestRun_Version(t *testing.T) {
	orig := version
	version = "v1.2.3"
	t.Cleanup(func() { version = orig })

	for _, arg := range []string{"version", "--version", "-v"} {
		var out, errOut bytes.Buffer
		code := Run(strings.NewReader(""), []string{arg}, &out, &errOut)
		if code != exitOK {
			t.Errorf("%s: exit = %d, want %d", arg, code, exitOK)
		}
		if out.String() != "skc v1.2.3\n" {
			t.Errorf("%s: stdout = %q, want %q", arg, out.String(), "skc v1.2.3\n")
		}
		if errOut.Len() != 0 {
			t.Errorf("%s: unexpected stderr = %q", arg, errOut.String())
		}
	}
}

func TestRun_VersionUnexpectedArg(t *testing.T) {
	for _, arg := range []string{"version", "--version", "-v"} {
		code, out := runWithInput(t, "", arg, "extra")
		if code != exitUsage {
			t.Errorf("%s extra: exit = %d, want %d", arg, code, exitUsage)
		}
		if !strings.Contains(out, "unexpected argument") {
			t.Errorf("%s extra: got %q", arg, out)
		}
	}
}

func TestRun_VersionBogusFlag(t *testing.T) {
	code, out := runWithInput(t, "", "version", "--bogus")
	if code != exitUsage {
		t.Fatalf("exit = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(out, "Usage: skc version [-h]") {
		t.Fatalf("got %q", out)
	}
}

func TestResolveVersion(t *testing.T) {
	makeInfo := func(ver string, ok bool) func() (*debug.BuildInfo, bool) {
		return func() (*debug.BuildInfo, bool) {
			if !ok {
				return nil, false
			}
			return &debug.BuildInfo{Main: debug.Module{Version: ver}}, true
		}
	}

	cases := []struct {
		name     string
		injected string
		info     func() (*debug.BuildInfo, bool)
		want     string
	}{
		{
			name:     "ldflags takes precedence",
			injected: "v0.1.4",
			info:     makeInfo("v0.1.3", true),
			want:     "v0.1.4",
		},
		{
			name:     "build info fallback when dev",
			injected: "dev",
			info:     makeInfo("v0.1.3", true),
			want:     "v0.1.3",
		},
		{
			name:     "ignores devel build info",
			injected: "dev",
			info:     makeInfo("(devel)", true),
			want:     "dev",
		},
		{
			name:     "handles missing build info",
			injected: "dev",
			info:     makeInfo("", false),
			want:     "dev",
		},
		{
			name:     "handles empty injected and nil reader",
			injected: "",
			info:     nil,
			want:     "dev",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveVersion(tc.injected, tc.info); got != tc.want {
				t.Errorf("resolveVersion(%q) = %q, want %q", tc.injected, got, tc.want)
			}
		})
	}
}
