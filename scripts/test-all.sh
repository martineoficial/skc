#!/usr/bin/env bash
# Runs every test script in order.
# Usage: ./scripts/test-all.sh
#
# Builds ./skc automatically so individual test scripts do not need to
# check for it themselves.

set -u
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "Building skc..."
if ! (cd "$PROJECT_DIR" && go build -o skc ./cmd/skc); then
    echo "error: build failed" >&2
    exit 1
fi
echo

overall=0

for script in "$SCRIPT_DIR"/test-*.sh; do
    [ "$(basename "$script")" = "test-all.sh" ] && continue
    echo "==============================================="
    echo "Running: $(basename "$script")"
    echo "==============================================="
    if ! "$script"; then
        overall=1
    fi
    echo
done

if [ "$overall" -eq 0 ]; then
    echo "ALL TEST SUITES PASSED"
    exit 0
else
    echo "SOME TEST SUITES FAILED"
    exit 1
fi