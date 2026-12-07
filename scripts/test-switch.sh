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

# run_switch <input> [env assignments...] [-- skc args...]
# Prints combined stdout+stderr. Sets EXIT_CODE via `return`.
run_switch() {
    local input="$1"; shift
    local envs=()
    local skc_args=()
    local sep=0
    local a
    for a in "$@"; do
        if [ "$a" = "--" ]; then
            sep=1
            continue
        fi
        if [ "$sep" -eq 0 ]; then
            envs+=("$a")
        else
            skc_args+=("$a")
        fi
    done

    local tmp_out
    tmp_out=$(mktemp)
    set +u
    printf '%s' "$input" | env "${envs[@]}" "$SKC" switch "${skc_args[@]}" >"$tmp_out" 2>&1
    local code=$?
    set -u
    cat "$tmp_out"
    rm -f "$tmp_out"
    return $code
}

# ---------------------------------------------------------------------------
# Input convention:
#   - If config has no Host blocks, the first prompt is
#     "Create a new Host block? [Y/n]". Answer "n" to abort.
#   - Single-key scenarios (key auto-selected):
#       line 1: select Host block (or "Create?" answer)
#       line 2: proceed
#       line 3+: Git sync prompts (only if accepted)
# ---------------------------------------------------------------------------

echo "== switch: no ~/.ssh/config =="
setup_tmphome
ensure_tmp_ssh
generate_key "$TMPHOME/.ssh/id_fake"
# Decline the "Create a new Host block?" prompt.
out=$(run_switch $'n\n' HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "no-config/message" "$out" "No Host blocks found"
assert_contains "no-config/aborted" "$out" "Aborted."
assert_exit "no-config/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== switch: no ~/.ssh/config, accept creation =="
setup_tmphome
ensure_tmp_ssh
generate_key "$TMPHOME/.ssh/id_new"
# Prompts:
#   1: Create? (y)
#   2: Host pattern (default: github.com)
#   3: HostName (default: same as pattern)
#   4: User (default: git)
#   5: proceed (default: y)
#   6: sync git (n)
out=$(run_switch $'y\n\n\n\n\nn\n' HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "create-new/message" "$out" "No Host blocks found"
assert_contains "create-new/summary" "$out" "action:           create Host block"
assert_contains "create-new/inserted" "$out" "inserted IdentityFile"
config_content=$(cat "$TMPHOME/.ssh/config")
assert_contains "create-new/host" "$config_content" "Host github.com"
assert_contains "create-new/hostname" "$config_content" "HostName github.com"
assert_contains "create-new/user" "$config_content" "User git"
assert_contains "create-new/identity" "$config_content" "IdentityFile $TMPHOME/.ssh/id_new"
assert_exit "create-new/exit" 0 "$EXIT_CODE"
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
echo "== switch: with git available, key email comment used as default =="
setup_tmphome
ensure_tmp_ssh
cat > "$TMPHOME/.ssh/config" <<'EOF'
Host github.com
    IdentityFile ~/.ssh/id_old
EOF
generate_key "$TMPHOME/.ssh/id_work" "work@company.com"
HOME="$TMPHOME" git config --global user.name "Original"
HOME="$TMPHOME" git config --global user.email "original@example.com"
# Prompts (all defaults via Enter):
#   1: Host block (1)
#   2: Proceed? (Y)
#   3: Sync Git identity? (Y, because key has email comment)
#   4: New user.name (Original)
#   5: New user.email (work@company.com from key)
#   6: Apply Git identity changes? (Y)
out=$(run_switch $'\n\n\n\n\n\n' HOME="$TMPHOME")
EXIT_CODE=$?
assert_contains "git-key-email/detected" "$out" "Detected email from key comment: work@company.com"
assert_contains "git-key-email/updated" "$out" "Git identity updated"
email_lines=$(HOME="$TMPHOME" git config --global --get-all user.email)
assert_eq "git-key-email/email-defaulted" "work@company.com" "$email_lines"
assert_exit "git-key-email/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
echo "== switch: --add with existing blocks =="
setup_tmphome
ensure_tmp_ssh
cat > "$TMPHOME/.ssh/config" <<'EOF'
Host github.com
    HostName github.com
    User git
    IdentityFile ~/.ssh/id_old
EOF
generate_key "$TMPHOME/.ssh/id_new"
# --pattern is preset, so the "Host pattern" prompt is skipped.
# Prompts:
#   1: HostName (default: gitlab.com)
#   2: User (default: git)
#   3: proceed (default: y)
#   4: sync git (n)
out=$(run_switch $'\n\n\nn\n' HOME="$TMPHOME" -- --add --pattern gitlab.com)
EXIT_CODE=$?
assert_contains "add-pattern/summary" "$out" "action:           create Host block"
assert_contains "add-pattern/inserted" "$out" "inserted IdentityFile"
config_content=$(cat "$TMPHOME/.ssh/config")
assert_contains "add-pattern/new-host" "$config_content" "Host gitlab.com"
assert_contains "add-pattern/old-still-there" "$config_content" "Host github.com"
assert_contains "add-pattern/old-identity" "$config_content" "IdentityFile ~/.ssh/id_old"
assert_exit "add-pattern/exit" 0 "$EXIT_CODE"
teardown_tmphome

# ---------------------------------------------------------------------------
summary