#!/bin/sh
# Run the sandbox stage 2 (ADR-0021) with the hardened configuration.
#   run.sh canary                                   isolation canaries only
#   run.sh trial <def_dir> <src_dir> <evidence_dir> canaries, then each step of the definition
# Every container (canaries and each step) gets the same flags from sandbox_run. Evidence is
# collected on the host only: step stdout/stderr/exit code come from docker's own streams into
# files the host creates; tools write only to a scratch /work that is never read as evidence.
# TRUSTFOLD_WEAKEN=network|root|writable|secret weakens ONE vector on purpose; only the CI
# self-test sets it, to prove the canaries catch it. Exit 42 = isolation check failed.
set -eu

IMAGE="node:24.23.0-bookworm-slim@sha256:f3690d9da7fcdea20facb2f14f08cbd0f6e442164d8b4bae44f11e850597b48f"
HERE=$(cd "$(dirname "$0")" && pwd)
mode=${1:-}
label="trustfold.trial=${GITHUB_RUN_ID:-local}-$$"
uid=$(id -u)
gid=$(id -g)

case "$mode" in
canary)
  def_dir=$(mktemp -d)
  src_dir=$(mktemp -d)
  evidence=$(mktemp -d)
  ;;
trial)
  def_dir=$2
  src_dir=$3
  evidence=$4
  ;;
*)
  echo "usage: run.sh canary | trial <def_dir> <src_dir> <evidence_dir>" >&2
  exit 2
  ;;
esac
work=$(mktemp -d)
mkdir -p "$work/home" "$evidence/steps"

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

# sandbox_run <workdir> <argv...>: the one place the container flags are defined.
sandbox_run() {
  wd=$1
  shift
  # shellcheck disable=SC2086 # empty optional flags must vanish
  docker run --rm --label "$label" \
    $network $user $readonly_root $extra_env \
    --cap-drop=ALL --security-opt=no-new-privileges \
    --pids-limit=512 --memory=8g --cpus=2 \
    --tmpfs "/tmp:rw,exec,nosuid,size=1g,uid=$uid,gid=$gid" \
    --volume "$HERE:/trial/harness:ro" \
    --volume "$def_dir:/trial/def:ro" \
    --volume "$src_dir:/src:ro" \
    --volume "$work:/work:rw" \
    --env HOME=/work/home --env CI=true --env NO_COLOR=1 --env NPM_CONFIG_UPDATE_NOTIFIER=false \
    --workdir "$wd" \
    "$IMAGE" "$@"
}

cleanup_check() {
  left=$(docker ps -a -q --filter "label=$label")
  vols=$(docker volume ls -q --filter "label=$label")
  if [ -n "$left$vols" ]; then
    echo "ISOLATION CHECK FAILED: cleanup (containers: $left; volumes: $vols)" >&2
    exit 42
  fi
  echo "cleanup: no containers or volumes left for $label" >&2
}

# 1. Canaries, in a container with the same flags as every step. Their JSON comes from stdout.
rc=0
sandbox_run /work node /trial/harness/harness.mjs > "$evidence/isolation.json" || rc=$?
cleanup_check
if [ "$rc" -ne 0 ]; then
  [ "$rc" -eq 42 ] || echo "ISOLATION CHECK FAILED: canary container exited $rc" >&2
  exit 42
fi
[ "$mode" = canary ] && exit 0

# 2. Steps. The host copies the source into the scratch dir; each step is its own container.
cp -a "$src_dir" "$work/src"
n=$(jq '.steps | length' "$def_dir/definition.json")
i=0
echo "[" > "$evidence/steps.json"
while [ "$i" -lt "$n" ]; do
  step=$(jq -c ".steps[$i]" "$def_dir/definition.json")
  name=$(printf '%s' "$step" | jq -r .name)
  cwd=$(printf '%s' "$step" | jq -r '.cwd // "."')
  timeout_s=$(printf '%s' "$step" | jq -r '.timeout_s // 120')
  # argv as positional parameters, without word splitting or a shell.
  eval "set -- $(printf '%s' "$step" | jq -r '.argv | map(@sh) | join(" ")')"
  t0=$(date +%s%3N)
  rc=0
  sandbox_run "/work/src/$cwd" timeout -s KILL "$timeout_s" "$@" \
    > "$evidence/steps/$i.stdout" 2> "$evidence/steps/$i.stderr" || rc=$?
  t1=$(date +%s%3N)
  cleanup_check
  [ "$i" -gt 0 ] && echo "," >> "$evidence/steps.json"
  printf '{"exit_code":%d,"duration_ms":%d}\n' "$rc" "$((t1 - t0))" >> "$evidence/steps.json"
  echo "step $i $name: exit $rc ($((t1 - t0)) ms)" >&2
  i=$((i + 1))
done
echo "]" >> "$evidence/steps.json"
