#!/usr/bin/env bash
# Shared helpers for skc test scripts.

# Counters
PASS=0
FAIL=0
FAILED_NAMES=()

# Global state for HOME manipulation
ORIGINAL_HOME="${HOME}"
TMPHOME=""

# setup_tmphome creates a fresh temporary home and points HOME at it.
setup_tmphome() {
    TMPHOME=$(mktemp -d)
    export HOME="$TMPHOME"
}

# teardown_tmphome removes the temporary home and restores HOME.
teardown_tmphome() {
    if [ -n "$TMPHOME" ] && [ -d "$TMPHOME" ]; then
        rm -rf "$TMPHOME"
    fi
    export HOME="$ORIGINAL_HOME"
    TMPHOME=""
}

# ensure_tmp_ssh creates ~/.ssh inside TMPHOME.
ensure_tmp_ssh() {
    mkdir -p "$TMPHOME/.ssh"
}

# cleanup_on_exit guarantees teardown even on unexpected exit.
cleanup_on_exit() {
    teardown_tmphome
}
trap cleanup_on_exit EXIT

# pass marks a test as passed.
pass() {
    PASS=$((PASS + 1))
}

# fail marks a test as failed with a message.
fail() {
    local name="$1"
    local msg="$2"
    FAIL=$((FAIL + 1))
    FAILED_NAMES+=("$name: $msg")
    printf '  [FAIL] %s: %s\n' "$name" "$msg" >&2
}

# assert_eq name expected actual
assert_eq() {
    local name="$1" expected="$2" actual="$3"
    if [ "$expected" = "$actual" ]; then
        pass
    else
        fail "$name" "expected [$expected], got [$actual]"
    fi
}

# assert_contains name haystack needle
assert_contains() {
    local name="$1" haystack="$2" needle="$3"
    if printf '%s' "$haystack" | grep -qF -- "$needle"; then
        pass
    else
        fail "$name" "expected to contain [$needle], got [$haystack]"
    fi
}

# assert_not_contains name haystack needle
assert_not_contains() {
    local name="$1" haystack="$2" needle="$3"
    if printf '%s' "$haystack" | grep -qF -- "$needle"; then
        fail "$name" "expected NOT to contain [$needle], got [$haystack]"
    else
        pass
    fi
}

# assert_file_exists name path
assert_file_exists() {
    local name="$1" path="$2"
    if [ -f "$path" ]; then
        pass
    else
        fail "$name" "expected file [$path] to exist"
    fi
}

# assert_file_missing name path
assert_file_missing() {
    local name="$1" path="$2"
    if [ ! -e "$path" ]; then
        pass
    else
        fail "$name" "expected [$path] to not exist"
    fi
}

# assert_exit name expected actual
assert_exit() {
    local name="$1" expected="$2" actual="$3"
    if [ "$expected" = "$actual" ]; then
        pass
    else
        fail "$name" "expected exit [$expected], got [$actual]"
    fi
}

# summary prints the final report and exits non-zero on failure.
summary() {
    local total=$((PASS + FAIL))
    printf '\n'
    if [ "$FAIL" -eq 0 ]; then
        printf '[OK] %d/%d tests passed\n' "$PASS" "$total"
        exit 0
    else
        printf '[FAIL] %d/%d tests failed\n' "$FAIL" "$total"
        printf 'Failures:\n'
        for f in "${FAILED_NAMES[@]}"; do
            printf '  - %s\n' "$f"
        done
        exit 1
    fi
}

# generate_key path comment (empty passphrase)
generate_key() {
    local path="$1" comment="${2:-test@skc}"
    ssh-keygen -t ed25519 -f "$path" -N "" -C "$comment" >/dev/null 2>&1
}