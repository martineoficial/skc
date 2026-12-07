# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.5] - 2026-12-07

### Changed

- `skc switch` now reads the selected key's `.pub` comment when it is an email
  address, suggests `Sync Git identity` with `[Y/n]`, and uses that email as
  the default for `user.email`.

## [0.1.4] - 2026-12-07

### Added

- `skc version` (`--version`, `-v`) to print the current version, with
  build-time `ldflags` injection (`Makefile`, release workflow) and
  `debug.ReadBuildInfo` fallback.

## [0.1.1] - 2026-11-27

### Added

- GitHub Actions CI (lint, test with race + coverage, shell suites).
- Automated release workflow triggered by `v*` tags (stripped binary +
  SHA256 checksums).
- `golangci-lint` configuration.

### Changed

- `skc list` now reports both `algorithm` (ed25519, rsa, ecdsa) and
  `format` (OPENSSH, RSA, ...).

## [0.1.0] - 2026-11-27

### Added

- `skc list`: list private keys found in `~/.ssh`, with algorithm and format.
- `skc create`: interactively create a new SSH key pair (ed25519, rsa, ecdsa),
  with optional passphrase. Never overwrites an existing key.
- `skc change`: change an existing key's comment or passphrase.
- `skc test`: test an SSH connection using a specific key, with GitHub
  "successfully authenticated" detection.
- `skc switch`: change the `IdentityFile` of a `Host` block in `~/.ssh/config`,
  with backup (`config.bak`), atomic write, and `ssh -G` verification.
- Optional Git identity sync after `skc switch` (updates global
  `user.name` and `user.email` via `--replace-all`).
- `-h` / `--help` per subcommand with detailed usage and examples.

### Notes

- Requires `ssh-keygen` and `ssh` in `PATH`.
- Optional: `git` for identity sync.
- Never modifies files outside `~/.ssh` and, when opted in, `~/.gitconfig`.
