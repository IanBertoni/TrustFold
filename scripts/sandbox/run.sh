#!/bin/sh
# Launch the sandbox run container (ADR-0021) with the hardened configuration.
#   run.sh canary                              isolation canaries only
#   run.sh trial <def_dir> <src_dir> <out_dir> canaries, then the definition's steps
# TRUSTFOLD_WEAKEN=network|root|writable|secret weakens ONE vector on purpose; only the
# CI self-test sets it, to prove the canaries catch it. Exit 42 = isolation check failed.
set -eu

IMAGE="node:24.23.0-bookworm-slim@sha256:f3690d9da7fcdea20facb2f14f08cbd0f6e442164d8b4bae44f11e850597b48f"
HERE=$(cd "$(dirname "$0")" && pwd)
mode=$1
label="trustfold.trial=${GITHUB_RUN_ID:-local}-$$"
uid=$(id -u)
gid=$(id -g)

case "$mode" in
canary)
  def_dir=$(mktemp -d)
  src_dir=$(mktemp -d)
  out_dir=$(mktemp -d)
  ;;
trial)
  def_dir=$2
  src_dir=$3
  out_dir=$4
  ;;
*)
  echo "usage: run.sh canary | trial <def_dir> <src_dir> <out_dir>" >&2
  exit 2
  ;;
esac
chmod 777 "$out_dir"

network="--network=none"
user="--user=$uid:$gid"
readonly_root="--read-only"
extra_env=""
case "${TRUSTFOLD_WEAKEN:-}" in
"") ;;
network) network="--network=bridge" ;;
root) user="--user=0:0" ;;
writable) readonly_root="" ;;
secret) extra_env="--env=GITHUB_TOKEN=weakened-on-purpose" ;;
*) echo "unknown TRUSTFOLD_WEAKEN=$TRUSTFOLD_WEAKEN" >&2; exit 2 ;;
esac

args=""
[ "$mode" = canary ] && args="--canary-only"

rc=0
# shellcheck disable=SC2086 # empty optional flags must vanish
docker run --rm --label "$label" \
  $network $user $readonly_root $extra_env \
  --cap-drop=ALL --security-opt=no-new-privileges \
  --pids-limit=512 --memory=8g --cpus=2 \
  --tmpfs "/work:rw,exec,nosuid,size=4g,uid=$uid,gid=$gid" \
  --tmpfs "/tmp:rw,exec,nosuid,size=1g,uid=$uid,gid=$gid" \
  --volume "$HERE:/trial/harness:ro" \
  --volume "$def_dir:/trial/def:ro" \
  --volume "$src_dir:/src:ro" \
  --volume "$out_dir:/out:rw" \
  "$IMAGE" node /trial/harness/harness.mjs $args || rc=$?

# Cleanup check (host side): nothing from this run may survive.
left=$(docker ps -a -q --filter "label=$label")
vols=$(docker volume ls -q --filter "label=$label")
if [ -n "$left$vols" ]; then
  echo "ISOLATION CHECK FAILED: cleanup (containers: $left; volumes: $vols)" >&2
  exit 42
fi
echo "cleanup: no containers or volumes left for $label"
exit "$rc"
