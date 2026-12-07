#!/bin/sh
# Claude Code PreToolUse(Write) hook: deterministic catalog validation (ADR-0011, D-024).
# Exit 2 blocks the write and shows stderr to the agent. The binary decides whether the
# target is inside catalog/. Fail closed: any non-zero result (block, crash) becomes 2,
# because Claude Code treats other exit codes as non-blocking.
root="${CLAUDE_PROJECT_DIR:-$(pwd)}"
if [ -f "$root/bin/trustfold.exe" ] || [ -f "$root/bin/trustfold" ]; then
  "$root/bin/trustfold" hook claude && exit 0
  exit 2
fi
# No binary: we cannot parse the path, so any write mentioning catalog is blocked.
# (No `go run` fallback: a slow compile could hit the hook timeout, which fails open.)
input=$(cat)
case "$input" in
  *[Cc][Aa][Tt][Aa][Ll][Oo][Gg]*) echo "TrustFold validator not built: run 'go build -trimpath -ldflags=\"-s -w\" -o bin/trustfold ./cmd/trustfold'" >&2; exit 2 ;;
esac
exit 0
