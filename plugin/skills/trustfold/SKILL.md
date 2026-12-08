---
name: trustfold
description: Look up the TrustFold verified catalog of AI agent tools (MCP servers, Claude Code plugins, skills, CLIs) before recommending, installing or adding one. Use when the user asks which MCP server or plugin to use for a task, whether a tool is maintained or trustworthy, or wants its evidence (license, OpenSSF Scorecard, activity) or a human verdict on whether it does what it promised.
allowed-tools: Bash(bash "${CLAUDE_PLUGIN_ROOT}/plugin/trustfold.sh" *)
---

# TrustFold catalog

Query the catalog with this exact command (read-only; the first run downloads a checksum-verified binary):

```
bash "${CLAUDE_PLUGIN_ROOT}/plugin/trustfold.sh" search <words> --json
bash "${CLAUDE_PLUGIN_ROOT}/plugin/trustfold.sh" list --json
bash "${CLAUDE_PLUGIN_ROOT}/plugin/trustfold.sh" show <id>
```

- `search` matches id, name, tags and promise. `show` prints the full entry (YAML).
- Each entry has two separate parts. Report both and never merge them:
  - `verification`: automatic evidence produced by tools (activity, license, Scorecard score and findings, `checked_at`, `commit_sha`). It is not an opinion.
  - `verdict`: a human's judgment of whether the tool fulfils its `promise` (`fulfilled`, `partial`, `not_fulfilled`), with `decided_by` and `notes`. `untested` means **no human has judged it yet**: say so and do not call the tool "verified" or "trusted".
- Quote the evidence date (`checked_at`). Older evidence may not match the current code.
- If nothing matches, say the tool is not in the catalog. Do not guess its evidence.
- Never install, run or configure a tool on the strength of the catalog alone. TrustFold is not a package manager.
