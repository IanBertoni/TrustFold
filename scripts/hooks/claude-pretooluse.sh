#!/bin/sh
# Claude Code PreToolUse(Write) hook: deterministic catalog validation (ADR-0011).
# Exit 2 blocks the write and shows stderr to the agent. The binary decides whether
# the target is inside catalog/; this script only finds a way to run it.
root="${CLAUDE_PROJECT_DIR:-$(pwd)}"
if [ -f "$root/bin/trustfold.exe" ] || [ -f "$root/bin/trustfold" ]; then
  exec "$root/bin/trustfold" hook claude
fi
if command -v go >/dev/null 2>&1; then
  cd "$root" && exec go run ./cmd/trustfold hook claude
fi
# shortcut: without binary or Go we cannot parse the path, so any write mentioning catalog is blocked (fail closed)
input=$(cat)
case "$input" in
  *catalog*) echo "TrustFold validator not available: run 'go build -o bin/trustfold ./cmd/trustfold'" >&2; exit 2 ;;
esac
exit 0
