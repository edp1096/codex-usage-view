#!/usr/bin/env bash
# Run inside an isolated Xvfb display with no access to user credentials.
set -euo pipefail
machine=$(uname -m)
case "$machine" in
    x86_64|amd64) arch=x64 ;;
    aarch64|arm64) arch=arm64 ;;
    *) echo "Unsupported Linux architecture: $machine" >&2; exit 1 ;;
esac
sandbox=$(mktemp -d)
pid=
stage="extract package"
cleanup() {
    local rc=$?
    if (( rc != 0 )); then
        echo "::error::Linux smoke test failed during $stage (exit $rc)" >&2
        if [[ -d "$sandbox/data" ]]; then
            find "$sandbox/data" -type f -printf '%f (%s bytes)\n' >&2
        fi
    fi
    if [[ -n "$pid" ]]; then
        kill "$pid" 2>/dev/null || true
        wait "$pid" 2>/dev/null || true
    fi
    rm -rf -- "$sandbox"
}
trap cleanup EXIT
tar -xzf "dist/CodexUsageView-linux-$arch.tar.gz" -C "$sandbox"
export HOME="$sandbox" CODEX_HOME="$sandbox/.codex" XDG_RUNTIME_DIR="$sandbox"
export WAYLAND_DISPLAY=disabled DBUS_SESSION_BUS_ADDRESS=disabled: LIBGL_ALWAYS_SOFTWARE=1
stage="window creation"
"$sandbox/CodexUsageView" &
pid=$!
window=$(timeout 30 xdotool search --sync --onlyvisible --name '^Usage View$')
stage="first frame"
# X11 maps the blank window before Gio finishes loading fonts and shaders.
deadline=$((SECONDS + 45))
while :; do
    kill -0 "$pid"
    colors=$(import -window "$window" -resize 64x64 -format '%k' info:)
    if (( colors > 8 )); then break; fi
    if (( SECONDS >= deadline )); then exit 1; fi
    sleep .2
done
echo "First frame rendered after ${SECONDS}s ($colors colors)"
stage="keyboard focus"
timeout 10 xdotool windowfocus --sync "$window"
# Let Gio process each edit and focus change before sending the next key.
frame_hash() {
    import -window "$window" -format '%#' info:
}
for key in 1 Tab 1; do
    stage="password entry ($key)"
    before=$(frame_hash)
    xdotool key --delay 100 "$key"
    deadline=$((SECONDS + 10))
    while [[ $(frame_hash) == "$before" ]]; do
        kill -0 "$pid"
        if (( SECONDS >= deadline )); then exit 1; fi
        sleep .1
    done
done
xdotool key Return
stage="vault and database creation"
deadline=$((SECONDS + 20))
until [[ -s "$sandbox/data/credentials.enc" && -s "$sandbox/data/usage.db" ]]; do
    kill -0 "$pid"
    if (( SECONDS >= deadline )); then exit 1; fi
    sleep .2
done
kill -0 "$pid"
echo "Disposable vault and database created"
