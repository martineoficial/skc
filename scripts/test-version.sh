#!/usr/bin/env bash
# Test suite for `skc version` / `--version` / `-v`.
# Usage: ./scripts/test-version.sh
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

# ---------------------------------------------------------------------------
echo "== version: version, --version, -v =="
for arg in version --version -v; do
    set +u
    out=$("$SKC" "$arg" 2>&1)
    EXIT_CODE=$?
    set -u
    assert_exit "$arg/exit" 0 "$EXIT_CODE"
    if printf '%s' "$out" | grep -qE '^skc [^[:space:]]+$'; then
        pass
    else
        fail "$arg/format" "expected 'skc <version>', got [$out]"
    fi
done

# ---------------------------------------------------------------------------
echo "== version: -h shows help =="
set +u
out=$("$SKC" version -h 2>&1)
EXIT_CODE=$?
set -u
assert_contains "help/usage" "$out" "Usage: skc version"
assert_exit "help/exit" 0 "$EXIT_CODE"

# ---------------------------------------------------------------------------
echo "== version: unexpected argument =="
set +u
out=$("$SKC" version extra 2>&1)
EXIT_CODE=$?
set -u
assert_contains "extra/error" "$out" "unexpected argument"
assert_exit "extra/exit" 2 "$EXIT_CODE"

# ---------------------------------------------------------------------------
summary
