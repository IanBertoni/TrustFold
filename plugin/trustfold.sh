#!/usr/bin/env bash
# TrustFold plugin runner (ADR-0027). Read-only: list, show, search. Downloads this OS's release
# binary once, checks it against the SHA-256 pinned in this plugin before every run, and points it
# at the catalog bundled with the plugin.
set -euo pipefail

version=v0.1.0-alpha
repo=IanBertoni/TrustFold

die() { echo "trustfold plugin: $*" >&2; exit 1; }

case "${1:-}" in
  list | show | search) ;;
  *) die "usage: trustfold.sh list|show <id>|search <query> [--json]" ;;
esac

root=$(cd "$(dirname "$0")/.." && pwd)

case "$(uname -s)" in
  Linux) os=linux ext= ;;
  Darwin) os=darwin ext= ;;
  MINGW* | MSYS* | CYGWIN*) os=windows ext=.exe ;;
  *) die "unsupported OS: $(uname -s)" ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *) die "unsupported architecture: $(uname -m)" ;;
esac
asset="trustfold_${os}_${arch}${ext}"

want=$(awk -v f="$asset" '$2 == f || $2 == "*" f { print $1 }' "$root/plugin/checksums.txt")
[ -n "$want" ] || die "no pinned checksum for $asset in $version (unsupported platform)"

sha256() {
  if command -v sha256sum > /dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d' ' -f1
}

dir="${XDG_CACHE_HOME:-$HOME/.cache}/trustfold/$version"
bin="$dir/$asset"
if [ ! -f "$bin" ]; then
  mkdir -p "$dir"
  tmp="$bin.download"
  echo "trustfold plugin: downloading $asset $version (once)..." >&2
  curl -fsSL --proto '=https' -o "$tmp" "https://github.com/$repo/releases/download/$version/$asset" ||
    { rm -f "$tmp"; die "download failed"; }
  chmod +x "$tmp"
  mv "$tmp" "$bin"
fi
if [ "$(sha256 "$bin")" != "$want" ]; then
  rm -f "$bin"
  die "checksum mismatch for $asset: deleted, not run"
fi

catalog="$root/catalog/tools"
[ "$os" = windows ] && catalog=$(cygpath -m "$catalog")
TRUSTFOLD_CATALOG="$catalog" exec "$bin" "$@"
