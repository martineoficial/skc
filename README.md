# skc

[![CI](https://github.com/martineoficial/skc/actions/workflows/ci.yml/badge.svg)](https://github.com/martineoficial/skc/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/martineoficial/skc)](https://github.com/martineoficial/skc/releases/latest)

CLI tool to manage SSH keys: creation, modification, connection testing,
and switching the active key, with optional Git identity synchronization.

## Status

Feature-complete for the core workflows. See [Development](#development)
for build and test instructions.

## Requirements

- Go 1.21+ (for building from source or `go install`)
- `ssh-keygen` and `ssh` in `PATH` (required at runtime)
- `git` in `PATH` (optional, only for identity sync)

## Platform support

- **Linux and macOS**: fully supported.
- **Windows**: builds and runs, with the following caveats:
  - Unix-style file permissions (`0700`, `0600`) are not enforced by
    Windows; `skc` sets them but Windows may ignore them.
  - `skc test` relies on `ssh` and `ssh-keygen` being available (OpenSSH
    is bundled with recent Windows versions).
  - Shell test suites (`scripts/test-*.sh`) are Unix-only; they are not
    run on Windows.

## Install

### With `go install` (recommended)

```bash
go install github.com/martineoficial/skc/cmd/skc@latest
```

This installs `skc` into `$GOBIN` (or `$GOPATH/bin`). Make sure that
directory is in your `PATH`.

### From source

```bash
git clone https://github.com/martineoficial/skc skc
cd skc
make install
```

### Build locally without installing

```bash
make build
./skc help
```

## Usage

Run `skc help` for the global help, or `skc &lt;command&gt; -h` for
command-specific help.

### Commands

- `skc list` — list private keys found in `~/.ssh`
- `skc create` — interactively create a new SSH key pair
- `skc change` — change an existing key's comment or passphrase
- `skc test` — test an SSH connection using a specific key
- `skc switch` — change which key a `Host` block in `~/.ssh/config` uses,
  or create a new `Host` block
- `skc doctor` — diagnose the SSH and Git environment
- `skc version` (`--version`, `-v`) — show the `skc` version
- `skc help` (`--help`, `-h`) — show global help

### Examples

**List keys:**

```bash
skc list
```

**Create a new ed25519 key:**

```bash
skc create
```

The tool prompts for key type, path, comment, and passphrase, shows a
summary, and only writes to disk after confirmation.

**Test a connection to GitHub with a specific key:**

```bash
skc test
```

**Switch the active key for a `Host` block:**

```bash
skc switch
```

If `~/.ssh/config` has no `Host` blocks, `skc switch` offers to create
one. To add a new block even when others exist:

```bash
skc switch --add --pattern gitlab.com
```

When `~/.ssh/config` already exists, the previous version is saved as
`config.bak`. The change is verified with `ssh -G` before success is
reported. If `git` is available, `skc` offers to sync the global
`user.name` and `user.email` after the switch (defaulting `user.email`
to the selected key's email comment when available).

**Diagnose the environment:**

```bash
skc doctor
```

Reports the status of external tools, `~/.ssh`, private keys (including
ssh-agent status), `~/.ssh/config`, git identity, and connectivity to
github.com.

### Safety notes

- `skc create` never overwrites an existing key at the target path.
- `skc switch` creates `~/.ssh/config.bak` before modifying an existing
  config file.
- `skc switch` writes the config atomically (temp file + rename), so a
  crash mid-write leaves the previous config intact.
- `skc` never modifies files outside `~/.ssh` and, when you opt in,
  `~/.gitconfig`.

## Development

See [CONTRIBUTING.md](CONTRIBUTING.md) for the contribution guide.

### Layout

```
cmd/skc/            entry point
internal/app/       process wiring (os.Args, exit codes)
internal/cli/       subcommand dispatch and prompt flows
internal/deps/      external tool detection (ssh-keygen, ssh, git)
internal/sshkey/    key generation, modification, listing, connection tests
internal/sshconfig/ ~/.ssh/config parsing and writing
internal/gitcfg/    ~/.gitconfig reading and writing
internal/ui/        interactive prompts
scripts/            shell test suites (lib.sh + test-*.sh)
```

### Build

```bash
make build
```

Cross-compile for Windows:

```bash
make build-windows
```

### Test

```bash
make test
```

This runs:

- `go test ./...` with coverage
- `./scripts/test-all.sh` (shell test suites for `list`, `switch`, and `version`)

To run unit tests only:

```bash
make test-unit
```

To run shell test suites only:

```bash
make test-shell
```

### Lint

```bash
make lint
```

Runs `go vet` and, if installed, `golangci-lint` and `shellcheck`.

### Clean

```bash
make clean
```

Removes the binary, coverage files, and `dist/`.

### Adding a new subcommand

1. Add the dispatch case in `internal/cli/root.go`.
2. Create `internal/cli/&lt;name&gt;.go` with `run&lt;Name&gt;`.
3. Add usage text in `internal/cli/usage.go`.
4. Add a shell test suite in `scripts/test-&lt;name&gt;.sh`.
5. Update this README.

## License

MIT — see [LICENSE](LICENSE).</
