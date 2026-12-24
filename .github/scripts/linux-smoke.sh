#!/usr/bin/env bash
# Run inside an isolated Xvfb display with no access to user credentials.
set -euo pipefail
sandbox=$(mktemp -d)
pid=
cleanup() {
    if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null || true; fi
    rm -rf -- "$sandbox"
}
trap cleanup EXIT
tar -xzf dist/CodexUsageView-linux-x64.tar.gz -C "$sandbox"
export HOME="$sandbox" CODEX_HOME="$sandbox/.codex" XDG_RUNTIME_DIR="$sandbox"
export WAYLAND_DISPLAY=disabled DBUS_SESSION_BUS_ADDRESS=disabled: LIBGL_ALWAYS_SOFTWARE=1
"$sandbox/CodexUsageView" &
pid=$!
window=$(timeout 30 xdotool search --sync --onlyvisible --name '^Usage View$')
xdotool windowfocus "$window"
sleep 1
xdotool key --delay 130 1 Tab 1 Return
for i in {1..50}; do
    [[ -s "$sandbox/data/usage.db" ]] && break
    sleep .2
done
test -s "$sandbox/data/credentials.enc"
test -s "$sandbox/data/usage.db"
kill -0 "$pid"
