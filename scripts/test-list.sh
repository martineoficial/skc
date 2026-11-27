#!/usr/bin/env bash
# Test suite for `skc list`.
# Usage: ./scripts/test-list.sh
# Requires: the skc binary built at ./skc (test-all.sh builds it; standalone
# runs need `go build -o skc ./cmd/skc` first).

set -u
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

SKC="$PROJECT_DIR/skc"
if [ ! -x "$SKC" ]; then
    echo "error: $SKC not found or not executable. Run: go build -o skc ./cmd/skc" >&2
    exit 1
fi

# Global exit code from the last run_list call.
EXIT_CODE=0

# run_list [env assignments...]
# Prints combined stdout+stderr. Sets EXIT_CODE via `return`.
run_list() {
    local tmp_out
    tmp_out=$(mktemp)

    set +u
    env "$@" "$SKC" list >"$tmp_out" 2>&1
    local code=$?
    set -u

    cat "$tmp_out"
    rm -f "$tmp_out"
    return $code
}

# ---------------------------------------------------------------------------
echo "== list: no ~/.ssh directory =="
setup_tmphome
out=$(run_list HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "no-ssh/message" "$out" "No private keys found"
assert_exit "no-ssh/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== list: empty ~/.ssh =="
setup_tmphome
ensure_tmp_ssh
out=$(run_list HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "empty/message" "$out" "No private keys found"
assert_exit "empty/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== list: one private key =="
setup_tmphome
ensure_tmp_ssh
generate_key "$TMPHOME/.ssh/id_ed25519"
out=$(run_list HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "one/count" "$out" "Found 1 private key(s)"
assert_contains "one/path" "$out" "$TMPHOME/.ssh/id_ed25519"
assert_contains "one/algorithm" "$out" "algorithm: ed25519"
assert_contains "one/format" "$out" "format: OPENSSH"
assert_not_contains "one/no-pub" "$out" "id_ed25519.pub"
assert_exit "one/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== list: multiple keys sorted by path =="
setup_tmphome
ensure_tmp_ssh
generate_key "$TMPHOME/.ssh/id_rsa_test"
generate_key "$TMPHOME/.ssh/id_alpha"
generate_key "$TMPHOME/.ssh/id_zulu"
out=$(run_list HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "multi/count" "$out" "Found 3 private key(s)"

line_alpha=$(printf '%s\n' "$out" | grep -n "id_alpha" | head -1 | cut -d: -f1)
line_rsa=$(printf '%s\n' "$out" | grep -n "id_rsa_test" | head -1 | cut -d: -f1)
line_zulu=$(printf '%s\n' "$out" | grep -n "id_zulu" | head -1 | cut -d: -f1)
if [ -n "$line_alpha" ] && [ -n "$line_rsa" ] && [ -n "$line_zulu" ] \
   && [ "$line_alpha" -lt "$line_rsa" ] && [ "$line_rsa" -lt "$line_zulu" ]; then
    pass
else
    fail "multi/sorted" "expected id_alpha < id_rsa_test < id_zulu (lines $line_alpha, $line_rsa, $line_zulu)"
fi
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== list: ignores .pub, known_hosts, config =="
setup_tmphome
ensure_tmp_ssh
generate_key "$TMPHOME/.ssh/id_real"
printf 'ssh-ed25519 AAAAfake fake@host\n' > "$TMPHOME/.ssh/id_real.pub"
printf 'host1 ssh-ed25519 AAAA\n' > "$TMPHOME/.ssh/known_hosts"
printf 'Host github.com\n    IdentityFile ~/.ssh/id_real\n' > "$TMPHOME/.ssh/config"
out=$(run_list HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "ignores/count" "$out" "Found 1 private key(s)"
assert_not_contains "ignores/pub" "$out" "id_real.pub"
assert_not_contains "ignores/known-hosts" "$out" "known_hosts"
assert_not_contains "ignores/config" "$out" ".ssh/config"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== list: ignores non-key text files =="
setup_tmphome
ensure_tmp_ssh
generate_key "$TMPHOME/.ssh/id_real"
printf 'not a key\n' > "$TMPHOME/.ssh/notes.txt"
printf -- '-----BEGIN CERTIFICATE-----\nfake\n' > "$TMPHOME/.ssh/cert.pem"
out=$(run_list HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "non-key/count" "$out" "Found 1 private key(s)"
assert_not_contains "non-key/notes" "$out" "notes.txt"
assert_not_contains "non-key/cert" "$out" "cert.pem"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== list: RSA and ECDSA algorithms detected =="
setup_tmphome
ensure_tmp_ssh
ssh-keygen -t rsa -b 2048 -f "$TMPHOME/.ssh/id_rsa" -N "" -C "test@skc" >/dev/null 2>&1
ssh-keygen -t ecdsa -f "$TMPHOME/.ssh/id_ecdsa" -N "" -C "test@skc" >/dev/null 2>&1
out=$(run_list HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "types/rsa" "$out" "algorithm: rsa"
assert_contains "types/ecdsa" "$out" "algorithm: ecdsa"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== list: ~/.ssh is a file (not a directory) =="
setup_tmphome
printf 'not a directory\n' > "$TMPHOME/.ssh"
out=$(run_list HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "invalid/message" "$out" "not a directory"
assert_exit "invalid/exit" 1 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== list: -h shows help =="
setup_tmphome
set +u
out=$("$SKC" list -h 2>&1)
EXIT_CODE=$?
set -u
assert_contains "help/usage" "$out" "Usage: skc list"
assert_contains "help/description" "$out" "List existing private keys"
assert_exit "help/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== list: --bogus flag =="
setup_tmphome
set +u
out=$("$SKC" list --bogus 2>&1)
EXIT_CODE=$?
set -u
assert_contains "bogus/error" "$out" "flag provided but not defined"
assert_contains "bogus/short-usage" "$out" "Usage: skc list [-h]"
assert_exit "bogus/exit" 2 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
summary