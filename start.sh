#!/bin/sh
# DRACOS supervisor script (Linux/macOS/Docker ENTRYPOINT).
#
# Usage:
#   ./start.sh                       Run in the foreground (Ctrl-C to stop).
#   nohup ./start.sh >dracos.log 2>&1 &   Run in the background.
#   ./start.sh -addr :9000           Pass extra arguments through to dracos.
#
# Start dracos and decide whether to restart it based on its exit code.
#
#   0      Normal stop          → exit the loop.
#   75     Legacy restart code  → restart immediately.
#   other  Crash                → exponential backoff (1→2→4… up to 60 seconds).
#
# This script never downloads, verifies, or replaces binaries.
set -u

cd "$(dirname "$0")" || exit 1

BIN=./dracos
if [ ! -x "$BIN" ] && [ -x ./dracos ]; then
	BIN=./dracos
fi
[ -x "$BIN" ] || { echo "[dracos] Executable not found: ./dracos (or legacy ./dracos)" >&2; exit 1; }

RESTART_CODE=75
MAX_DELAY=60

child=0
stopping=0

# Forward stop signals to the dracos process.
#
# Required in Docker: docker stop sends SIGTERM to PID 1 (this script), not
# its child. Forwarding lets dracos shut down gracefully instead of being
# killed after the timeout.
forward() {
	stopping=1
	if [ "$child" -ne 0 ]; then
		kill -TERM "$child" 2>/dev/null || true
	fi
}
trap forward INT TERM

delay=1
while :; do
	"$BIN" "$@" &
	child=$!

	# A signal can interrupt wait and return a code >128 while the child is
	# still shutting down. Wait again to get its actual exit code.
	wait "$child"
	code=$?
	if [ "$code" -gt 128 ]; then
		wait "$child"
		code=$?
	fi
	child=0

	if [ "$stopping" -eq 1 ]; then
		echo "[dracos] Stopped."
		exit 0
	fi

	case "$code" in
		0)
			echo "[dracos] Exited normally."
			exit 0
			;;
		"$RESTART_CODE")
			# Support the DRACOS supervisor restart code.
			echo "[dracos] Restart requested."
			delay=1
			;;
		*)
			echo "[dracos] Exited unexpectedly (code=$code); restarting in ${delay}s." >&2
			sleep "$delay"
			delay=$((delay * 2))
			[ "$delay" -gt "$MAX_DELAY" ] && delay=$MAX_DELAY
			;;
	esac
done
