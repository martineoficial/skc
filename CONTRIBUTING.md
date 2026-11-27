# Contributing to skc

Thanks for your interest. This guide covers the basics.

## Reporting bugs

Open an issue with:

- The command you ran (`skc <cmd>` and the inputs you provided).
- The output (stdout and stderr), with sensitive paths masked if needed.
- Your OS and `ssh -V` output (`skc` relies on OpenSSH behavior).
- What you expected to happen.

## Suggesting features

Open an issue first. Describe the use case, not just the implementation.
`skc` aims to stay small and focused: new subcommands should solve a
recurring, concrete workflow.

## Development setup

Requirements:

- Go 1.21+
- `ssh-keygen` and `ssh` in `PATH`
- `git` in `PATH` (optional, only for identity sync)

Clone and build:

```bash
git clone https://github.com/martineoficial/skc skc
cd skc
make build
./skc help
```

## Running tests

```bash
make test
```

This runs:

- `go test ./...` with coverage (`make test-unit`)
- `./scripts/test-all.sh` (`make test-shell`)

Individual shell suites:

```bash
make build
./scripts/test-list.sh
./scripts/test-switch.sh
```

All shell tests use `TMPHOME=$(mktemp -d)` and never touch your real
`~/.ssh` or `~/.gitconfig`.

## Code layout

See the Development section in `README.md` for the package layout and
how to add a new subcommand.

## Code conventions

- Go code follows `gofmt`. Run `gofmt -w .` before committing.
- Comments on exported identifiers start with the identifier name.
- Error messages are lowercase, no trailing punctuation (Go convention).
- Avoid new dependencies unless clearly justified. The current tree uses
  only the Go standard library.
- Shell scripts use `set -u` and source `scripts/lib.sh` for shared helpers.

## Commit messages

Use a short subject line (≤ 72 chars) in the imperative mood, followed by
an optional body explaining why. Example:

```
switch: preserve indentation when rewriting config

The previous implementation always used four spaces, ignoring the
user's existing style. Now it detects the indentation of the block
being edited.
```

## Pull requests

- Keep changes focused. One logical change per PR.
- Include tests when adding behavior (unit tests for pure logic, shell
  suite for CLI flows).
- Ensure `make test` passes locally before opening the PR.
- Update `README.md` if the user-facing behavior changes.

## License

By contributing, you agree that your contributions are licensed under
the MIT License (see `LICENSE`).
