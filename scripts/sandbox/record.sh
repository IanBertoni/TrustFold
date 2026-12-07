#!/bin/bash
# Build a trial record (docs/trials.md) from the harness output, on the runner host.
#   record.sh <definition.json> <out_dir> <record.json>
# Needs the GitHub Actions environment (GITHUB_RUN_ID, ImageOS, ...) and STARTED_AT.
set -euo pipefail

def=$1
out=$2
record=$3
here=$(cd "$(dirname "$0")" && pwd)
sha() { sha256sum "$1" | cut -d' ' -f1; }

tmp=$(mktemp -d)
n=$(jq '.steps | length' "$def")
for ((i = 0; i < n; i++)); do
  head -c 4000 "$out/steps/$i.stdout" > "$tmp/so"
  head -c 4000 "$out/steps/$i.stderr" > "$tmp/se"
  jq -n \
    --argjson step "$(jq -c ".steps[$i]" "$def")" \
    --argjson res "$(jq -c ".[$i]" "$out/steps.json")" \
    --arg sosha "$(sha "$out/steps/$i.stdout")" \
    --arg sesha "$(sha "$out/steps/$i.stderr")" \
    --rawfile soex "$tmp/so" --rawfile seex "$tmp/se" \
    '{name: $step.name, argv: $step.argv, compare: $step.compare,
      exit_code: $res.exit_code, duration_ms: $res.duration_ms,
      stdout_sha256: $sosha, stderr_sha256: $sesha,
      stdout_excerpt: $soex, stderr_excerpt: $seex}' >> "$tmp/steps.jsonl"
done

cat "$here/harness.mjs" "$here/run.sh" > "$tmp/harness"
jq -n \
  --slurpfile def "$def" \
  --slurpfile steps "$tmp/steps.jsonl" \
  --slurpfile iso "$out/isolation.json" \
  --arg defsha "$(sha "$def")" \
  --arg harness "$(sha "$tmp/harness")" \
  --arg docker "$(docker version --format '{{.Server.Version}}')" \
  --arg os "${ImageOS:?}" --arg imgver "${ImageVersion:?}" \
  --arg runid "${GITHUB_RUN_ID:?}" --arg attempt "${GITHUB_RUN_ATTEMPT:?}" \
  --arg url "${GITHUB_SERVER_URL:?}/${GITHUB_REPOSITORY:?}/actions/runs/${GITHUB_RUN_ID}" \
  --arg wsha "${GITHUB_SHA:?}" --arg started "${STARTED_AT:?}" \
  '$def[0] as $d | {
    trial_version: "1", tool_id: $d.tool_id, repo_url: $d.repo_url, commit_sha: $d.commit_sha,
    definition_sha256: $defsha,
    sandbox: {harness_sha256: $harness, image: $d.image, network: "none",
              runner_os: $os, runner_image_version: $imgver, docker_version: $docker},
    run: {id: $runid, attempt: $attempt, url: $url, workflow_sha: $wsha, started_at: $started},
    isolation_checks: $iso[0], steps: $steps}' > "$record"
rm -rf "$tmp"
echo "record: $record"
jq -r '.steps[] | "\(.name) compare=\(.compare) exit=\(.exit_code) stdout_sha256=\(.stdout_sha256) stderr_sha256=\(.stderr_sha256)"' "$record"
