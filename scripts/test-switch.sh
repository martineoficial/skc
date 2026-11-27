#!/usr/bin/env bash
# Test suite for `skc switch`.
# Usage: ./scripts/test-switch.sh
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

# Global exit code from the last run_switch call.
EXIT_CODE=0

# run_switch <input> [env assignments...]
# Prints combined stdout+stderr. Sets EXIT_CODE via `return` so the caller
# can capture it after $(...) without relying on subshell variable leakage.
run_switch() {
    local input="$1"; shift
    local tmp_out
    tmp_out=$(mktemp)

    set +u
    printf '%s' "$input" | env "$@" "$SKC" switch >"$tmp_out" 2>&1
    local code=$?
    set -u

    cat "$tmp_out"
    rm -f "$tmp_out"
    return $code
}

# ---------------------------------------------------------------------------
# Input convention (single-key scenarios):
#   line 1 -> Select Host block
#   line 2 -> Proceed?
#   line 3+ -> Git sync prompts (only if accepted)
#
# Multi-key scenarios would need an extra line for the key choice, but the
# current suite uses single-key setups everywhere.
# ---------------------------------------------------------------------------

echo "== switch: no ~/.ssh/config =="
setup_tmphome
out=$(run_switch '' HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "no-config/message" "$out" "No Host blocks found"
assert_exit "no-config/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== switch: config without any private keys =="
setup_tmphome
ensure_tmp_ssh
cat > "$TMPHOME/.ssh/config" <<'EOF'
Host github.com
    IdentityFile ~/.ssh/id_old
EOF
out=$(run_switch '' HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "no-keys/message" "$out" "No private keys found"
assert_exit "no-keys/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== switch: replace existing IdentityFile =="
setup_tmphome
ensure_tmp_ssh
cat > "$TMPHOME/.ssh/config" <<'EOF'
Host github.com
    IdentityFile ~/.ssh/id_old
EOF
generate_key "$TMPHOME/.ssh/id_new"
# Input: block=default, proceed=default, sync=decline (n)
out=$(run_switch $'\n\nn\n' HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "replace/updated" "$out" "replaced IdentityFile"
assert_contains "replace/verified" "$out" "Verified: ssh -G reports the new identity"
assert_file_exists "replace/backup" "$TMPHOME/.ssh/config.bak"
new_content=$(cat "$TMPHOME/.ssh/config")
assert_contains "replace/new-line" "$new_content" "IdentityFile $TMPHOME/.ssh/id_new"
assert_not_contains "replace/old-gone" "$new_content" "id_old"
assert_exit "replace/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== switch: insert IdentityFile into block that had none =="
setup_tmphome
ensure_tmp_ssh
cat > "$TMPHOME/.ssh/config" <<'EOF'
Host example
    HostName example.com
    User admin
EOF
generate_key "$TMPHOME/.ssh/id_new"
out=$(run_switch $'\n\nn\n' HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "insert/updated" "$out" "inserted IdentityFile"
new_content=$(cat "$TMPHOME/.ssh/config")
assert_contains "insert/new-line" "$new_content" "IdentityFile $TMPHOME/.ssh/id_new"
assert_exit "insert/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== switch: multiple IdentityFile lines collapse to one =="
setup_tmphome
ensure_tmp_ssh
cat > "$TMPHOME/.ssh/config" <<'EOF'
Host multi
    HostName example.com
    IdentityFile ~/.ssh/id_a
    IdentityFile ~/.ssh/id_b
    IdentityFile ~/.ssh/id_c
EOF
generate_key "$TMPHOME/.ssh/id_new"
out=$(run_switch $'\n\nn\n' HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "multi/updated" "$out" "replaced IdentityFile"
count=$(grep -c "^    IdentityFile" "$TMPHOME/.ssh/config")
assert_eq "multi/only-one" 1 "$count"
assert_exit "multi/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== switch: abort leaves config untouched =="
setup_tmphome
ensure_tmp_ssh
cat > "$TMPHOME/.ssh/config" <<'EOF'
Host github.com
    IdentityFile ~/.ssh/id_old
EOF
generate_key "$TMPHOME/.ssh/id_new"
before=$(cat "$TMPHOME/.ssh/config")
# Input: block=default, proceed=decline (n)
out=$(run_switch $'\nn\n' HOME="$TMPHOME")
EXIT_CODE=$?
after=$(cat "$TMPHOME/.ssh/config")
assert_contains "abort/message" "$out" "Aborted."
assert_eq "abort/config-unchanged" "$before" "$after"
assert_file_missing "abort/no-backup" "$TMPHOME/.ssh/config.bak"
assert_exit "abort/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== switch: with git available, decline sync =="
setup_tmphome
ensure_tmp_ssh
cat > "$TMPHOME/.ssh/config" <<'EOF'
Host github.com
    IdentityFile ~/.ssh/id_old
EOF
generate_key "$TMPHOME/.ssh/id_new"
HOME="$TMPHOME" git config --global user.name "Original"
HOME="$TMPHOME" git config --global user.email "original@example.com"
# Input: block=default, proceed=default, sync=decline (n)
out=$(run_switch $'\n\nn\n' HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "git-decline/message" "$out" "Git identity unchanged"
name_all=$(HOME="$TMPHOME" git config --global --get-all user.name)
assert_eq "git-decline/name" "Original" "$name_all"
assert_exit "git-decline/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== switch: with git available, accept sync with new values =="
setup_tmphome
ensure_tmp_ssh
cat > "$TMPHOME/.ssh/config" <<'EOF'
Host github.com
    IdentityFile ~/.ssh/id_old
EOF
generate_key "$TMPHOME/.ssh/id_new"
HOME="$TMPHOME" git config --global user.name "Original"
HOME="$TMPHOME" git config --global user.email "original@example.com"
# Input:
#   1: block=default
#   2: proceed=default
#   3: sync=yes
#   4: user.name = "New Name"
#   5: user.email = "new@example.com"
#   6: apply=default (yes)
out=$(run_switch $'\n\ny\nNew Name\nnew@example.com\n\n' HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "git-accept/updated" "$out" "Git identity updated"
name_lines=$(HOME="$TMPHOME" git config --global --get-all user.name)
assert_eq "git-accept/name-single" "New Name" "$name_lines"
email_lines=$(HOME="$TMPHOME" git config --global --get-all user.email)
assert_eq "git-accept/email-single" "new@example.com" "$email_lines"
assert_exit "git-accept/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
summary