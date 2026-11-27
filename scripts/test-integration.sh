#!/usr/bin/env bash
# Integration test: real sshd, real ssh, real key.
# Requires: sshd, ssh-keygen, ssh in PATH. Skipped if sshd is not available.
#
# Usage: ./scripts/test-integration.sh
# Requires: the skc binary built at ./skc (test-all.sh builds it; standalone
# runs need `go build -o skc ./cmd/skc` first).
#
# Set SKC_SKIP_INTEGRATION=1 to skip unconditionally (used in CI).

set -u
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

if [ "${SKC_SKIP_INTEGRATION:-}" = "1" ]; then
    echo "SKC_SKIP_INTEGRATION=1, skipping integration tests"
    exit 0
fi

SKC="$PROJECT_DIR/skc"
if [ ! -x "$SKC" ]; then
    echo "error: $SKC not found or not executable. Run: go build -o skc ./cmd/skc" >&2
    exit 1
fi

if ! command -v sshd >/dev/null 2>&1; then
    echo "sshd not found, skipping integration tests"
    exit 0
fi

if ! command -v ssh >/dev/null 2>&1; then
    echo "ssh not found, skipping integration tests"
    exit 0
fi

if ! command -v python3 >/dev/null 2>&1; then
    echo "python3 not found (needed to pick a free port), skipping"
    exit 0
fi

# Portable port allocation: ask the kernel for a free port by binding.
pick_port() {
    python3 - <<'PY'
import socket
s = socket.socket()
s.bind(("127.0.0.1", 0))
print(s.getsockname()[1])
s.close()
PY
}

PORT="$(pick_port)"
if [ -z "$PORT" ]; then
    echo "could not allocate a port, skipping"
    exit 0
fi

# Global exit code from the last run_skc call.
EXIT_CODE=0

# run_skc <input> <args...>
# Prints combined stdout+stderr. Sets EXIT_CODE via `return`.
run_skc() {
    local input="$1"; shift
    local tmp_out
    tmp_out=$(mktemp)

    set +u
    printf '%s' "$input" | env HOME="$TMPHOME" "$SKC" "$@" >"$tmp_out" 2>&1
    local code=$?
    set -u

    cat "$tmp_out"
    rm -f "$tmp_out"
    return $code
}

# --- setup ---
setup_tmphome
mkdir -p "$TMPHOME/sshd"
SSHD_DIR="$TMPHOME/sshd"
HOST_KEY="$SSHD_DIR/host_key"
CLIENT_KEY="$TMPHOME/.ssh/id_ed25519"

echo "== integration: prepare sshd on port $PORT =="

# Generate host key
ssh-keygen -t ed25519 -f "$HOST_KEY" -N "" -C "host@test" >/dev/null 2>&1

# sshd config: isolate everything in TMPHOME, no PAM, no root login.
cat > "$SSHD_DIR/sshd_config" <<EOF
Port $PORT
ListenAddress 127.0.0.1
HostKey $HOST_KEY
PidFile $SSHD_DIR/sshd.pid
AuthorizedKeysFile $TMPHOME/.ssh/authorized_keys
PasswordAuthentication no
PubkeyAuthentication yes
PermitRootLogin no
UsePAM no
StrictModes no
LogLevel ERROR
EOF

# Create the client's ~/.ssh and a placeholder authorized_keys so the file
# exists before sshd starts.
mkdir -p "$TMPHOME/.ssh"
touch "$TMPHOME/.ssh/authorized_keys"
chmod 600 "$TMPHOME/.ssh/authorized_keys"

# Start sshd in the foreground as the current user; sshd daemonizes unless
# -D is passed. We use -D and background the process ourselves.
SSHD_BIN="$(command -v sshd)"
if [ ! -x "$SSHD_BIN" ]; then
    echo "sshd binary not executable, skipping"
    teardown_tmphome
    exit 0
fi

"$SSHD_BIN" -D -f "$SSHD_DIR/sshd_config" -E "$SSHD_DIR/sshd.log" &
SSHD_PID=$!

# Cleanup: kill sshd, remove TMPHOME.
cleanup_sshd() {
    if [ -n "${SSHD_PID:-}" ] && kill -0 "$SSHD_PID" 2>/dev/null; then
        kill "$SSHD_PID" 2>/dev/null
        wait "$SSHD_PID" 2>/dev/null
    fi
    teardown_tmphome
}
trap cleanup_sshd EXIT

# Wait for sshd to accept TCP connections (up to 6 seconds).
for _ in $(seq 1 30); do
    if (echo >/dev/tcp/127.0.0.1/"$PORT") 2>/dev/null; then
        break
    fi
    sleep 0.2
done

# --- test: skc create generates a key ---
echo "== integration: skc create generates an ed25519 key =="
out=$(run_skc $'\n\nme@integration\nn\n\n' create)
EXIT_CODE=$?
assert_contains "create/success" "$out" "Key created successfully"
assert_exit "create/exit" 0 "$EXIT_CODE"
assert_file_exists "create/key" "$CLIENT_KEY"

# --- test: add the public key to authorized_keys ---
echo "== integration: authorize the generated key =="
cat "$CLIENT_KEY.pub" >> "$TMPHOME/.ssh/authorized_keys"
chmod 600 "$TMPHOME/.ssh/authorized_keys"

# --- test: skc test against the local sshd ---
echo "== integration: skc test connects to local sshd =="
# `skc test` prompt order (single key):
#   1: host to test
#   2: proceed
# The key is auto-selected.
out=$(run_skc $'skc@127.0.0.1 -p '"$PORT"$'\n\n' test)
EXIT_CODE=$?
assert_contains "test/success" "$out" "Result: SUCCESS"
assert_exit "test/exit" 0 "$EXIT_CODE"

# --- test: skc switch writes config and test still works ---
echo "== integration: skc switch updates config =="
cat > "$TMPHOME/.ssh/config" <<'EOF'
Host integration
    HostName 127.0.0.1
EOF
# Prompt order (single host, single key):
#   1: select host (default)
#   2: proceed (default)
#   3: sync git (n)
out=$(run_skc $'\n\nn\n' switch)
EXIT_CODE=$?
assert_contains "switch/inserted" "$out" "inserted IdentityFile"
config_content=$(cat "$TMPHOME/.ssh/config")
assert_contains "switch/new-line" "$config_content" "IdentityFile $CLIENT_KEY"
assert_exit "switch/exit" 0 "$EXIT_CODE"

# --- done ---
summary