#!/bin/sh
# Sandbox stage 1, dependencies (ADR-0021): npm ci --ignore-scripts, nothing from the tool runs.
#   stage1-npm.sh <src_dir> <image> <dir>...   (dirs relative to src_dir)
# Shared by trial.yml and the CI test (ci.yml, sandbox-canaries), so both run the same flags.
set -eu
src=$1; image=$2; shift 2
HERE=$(cd "$(dirname "$0")" && pwd)

# A project .npmrc could set node-options (code run by npm itself) or another registry:
# drop them all, and accept only lockfiles whose packages come from the npm registry.
# Any kind of entry named .npmrc (file, symlink, directory) goes.
find "$src" -name .npmrc -print -exec rm -rf {} +
for d in "$@"; do
  lock="$src/$d/package-lock.json"
  [ -f "$lock" ] && [ ! -L "$lock" ] || { echo "::error::$d has no regular package-lock.json"; exit 1; }
  # npm ci reads npm-shrinkwrap.json instead of package-lock.json when both exist: the
  # file checked below must be the file npm installs from, so any shrinkwrap is refused.
  if [ -e "$src/$d/npm-shrinkwrap.json" ] || [ -L "$src/$d/npm-shrinkwrap.json" ]; then
    echo "::error::$d has npm-shrinkwrap.json; only package-lock.json is supported"; exit 1
  fi
  bad=$(jq -r -f "$HERE/lockfile-rule.jq" "$lock")
  [ -z "$bad" ] || { echo "::error::$d/package-lock.json is not registry-only:"; echo "$bad"; exit 1; }
done
docker pull -q "$image"
for d in "$@"; do
  echo "npm ci --ignore-scripts in $d"
  # Distinct missing files in the empty tmpfs: no user/global config (npm refuses to load one path twice).
  docker run --rm --network=bridge --user "$(id -u):$(id -g)" --cap-drop=ALL --security-opt=no-new-privileges \
    --env HOME=/tmp --env NPM_CONFIG_USERCONFIG=/tmp/no-user-npmrc --env NPM_CONFIG_GLOBALCONFIG=/tmp/no-global-npmrc \
    --tmpfs /tmp:rw,exec,size=2g --volume "$src:/src:rw" --workdir "/src/$d" \
    "$image" npm ci --ignore-scripts --no-audit --no-fund --registry=https://registry.npmjs.org/
done
