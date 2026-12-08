# Contributing to TrustFold

TrustFold is a verified catalog of AI agent tools (MCP servers, Claude Code plugins, skills). Each entry pairs **automated evidence** (produced by tools) with a **human verdict** (written by a person). This guide covers the setup and the rules that keep those two apart.

Internal design documents are in Spanish (`docs/`). This guide and the README are in English.

## 1. Setup

### Requirements

- **Go** (the module targets Go 1.27; see `go.mod`).
- **git**, with a POSIX `sh` for the hooks. On Windows, Git for Windows provides it.
- **GitHub CLI** (`gh`), optional but the easiest way to get a token.
- **OpenSSF Scorecard v5.7.0**, only to collect evidence (`verify`).

### Build and enable the hooks (once per clone)

```
go build -trimpath -ldflags="-s -w" -o bin/trustfold ./cmd/trustfold
git config core.hooksPath scripts/git-hooks
go test ./...
```

- `bin/` is ignored by git. Rebuild after pulling changes to `cmd/` or `internal/`.
- `core.hooksPath` turns on the versioned **pre-commit** hook (`scripts/git-hooks/pre-commit`): it validates the *staged* catalog and warns when `progress.md` is not part of a commit. **Never commit with `--no-verify`.**
- The **Claude Code hook** (`scripts/hooks/claude-pretooluse.sh`, configured in `.claude/settings.json`) runs `bin/trustfold hook claude` before every Write/Edit/MultiEdit. If the binary is missing, any write that mentions `catalog` is blocked.

### Install Scorecard v5.7.0

`verify` runs only the exact Scorecard v5.7.0 executable: it checks the binary's SHA-256 against hashes pinned per platform in `internal/evidence/scorecard.go`, and refuses anything else.

1. Download `scorecard_5.7.0_<os>_<arch>.tar.gz` and `scorecard_checksums.txt` from the [v5.7.0 release](https://github.com/ossf/scorecard/releases/tag/v5.7.0). With `gh`:
   ```
   gh release download v5.7.0 -R ossf/scorecard -p 'scorecard_5.7.0_<os>_<arch>.tar.gz' -p scorecard_checksums.txt
   ```
2. Verify the tarball: `sha256sum` must print the value listed in `scorecard_checksums.txt`.
3. Extract it, then put `scorecard` on your `PATH` or point `TRUSTFOLD_SCORECARD` at it.

The executable is about 85 MB and is not stored in this repository.

### GitHub token

`verify` reads `GITHUB_AUTH_TOKEN` (or `GITHUB_TOKEN`). Never commit a token or paste one into a catalog entry.

```
export GITHUB_AUTH_TOKEN="$(gh auth token)"
```

### The Claude Code plugin

Users install it with `/plugin marketplace add IanBertoni/TrustFold` and `/plugin install trustfold@trustfold` (see the README). To test local changes to `plugin/` or `.claude-plugin/`, run `claude plugin validate .` and start a session with `claude --plugin-dir .`.

The plugin runs a release binary, not your build ([ADR-0027](docs/decisions/0027-plugin-y-binarios-en-releases.md)). To ship a new binary:

1. Push a tag `vX.Y.Z` (with a `-suffix` it is published as a prerelease) on a commit whose CI is green. `release.yml` runs the tests, builds for linux/darwin (amd64, arm64) and windows/amd64 and publishes them with `checksums.txt`.
2. In one PR, set `version` in `plugin/trustfold.sh` to the tag and copy the release's `checksums.txt` into `plugin/checksums.txt`. The plugin only runs a binary whose SHA-256 matches that pinned file.

## 2. Adding a catalog entry

Entries live in `catalog/tools/<id>.yaml`, one file per tool. The contract is [`docs/schema.md`](docs/schema.md) (v0.3.0).

With Claude Code, run **`/add-tool <repo_url>`**. It walks through:

1. **Source and promise.** You provide where you found the tool (platform, URL, author, date) and what the source claims it does. Nothing is guessed. If there is no video or post, the platform is `direct` and the URL is `null`.
2. **New or existing.** If the `repo_url` is already in the catalog, the command switches to **update mode**: it re-verifies the tool and rewrites only the `verification` block. It never touches the verdict, and it warns you if the commit changed under an existing verdict or a sandbox definition.
3. **Evidence.** It runs `bin/trustfold verify <repo_url>`. The `verifier` subagent (read-only) reviews the block; nobody edits it by hand.
4. **Draft.** `verdict` is always `untested` at this point.
5. **Curation.** The `curator` subagent (read-only) checks the draft against the principles in `CLAUDE.md` and the schema, and approves it or asks for changes.
6. **Write.** The whole entry is written with Write. The Claude Code hook validates it; partial Edit/MultiEdit on `catalog/` is blocked ([ADR-0012](docs/decisions/0012-escritura-en-catalogo.md)).

Without Claude Code, write the file yourself, run `bin/trustfold validate`, and commit. The pre-commit hook validates it again.

Rules that apply either way:

- **Never paste credentials into an entry.** Rule R7 rejects recognizable formats (GitHub, AWS, Anthropic, OpenAI, Slack, Google, GitLab and npm tokens, private keys, JWTs, URLs with a password) without echoing them, but a secret with no known format would pass ([ADR-0022](docs/decisions/0022-r7-credenciales-en-texto-libre.md)).
- **Never invent URLs, authors, dates, scores or SHAs.** Unknown values are `null` or omitted ("omitted = not evaluated", [ADR-0015](docs/decisions/0015-evidencia-subcampos-opcionales.md)).
- URLs must be real, never placeholders like `<owner>` or `example.com` (rule U1, [ADR-0010](docs/decisions/0010-urls-verificables.md)).
- The `promise` paraphrases the source and never copies it: the source belongs to its author.

## 3. Collecting evidence with `verify`

```
bin/trustfold verify <id | https://github.com/owner/repo>
```

- It **prints** a `verification:` block and never writes the catalog.
- Exit codes:
  - **0:** a `completed` block.
  - **1:** a `failed` block. Use it as is; it cannot back a positive verdict.
  - **2:** no block (rate limit, missing repository, non-GitHub host, wrong Scorecard binary). The entry keeps its current verification, which is `pending` for a new tool.
- Findings follow [ADR-0013](docs/decisions/0013-mapeo-scorecard.md): Critical/High checks scoring below 10 and Medium/Low checks scoring below 5. Scorecard's own wording is kept verbatim.
- **Rate limit.** One verification costs about 77 GitHub API calls and takes 5–60 seconds, so one token allows roughly 60–70 verifications per hour. `verify` refuses to start with fewer than 150 calls left and prints when the quota resets. There is no cache or batch mode yet: when re-verifying many entries (for example, after a Scorecard upgrade), spread the work across hourly windows.
- Only `github.com` repositories are supported.
- To read a catalog from another directory, set `TRUSTFOLD_CATALOG` to its `catalog/tools` path; `list`, `show`, `search`, `validate` and `verify` use it.

### Running a tool: sandbox trials

A trial runs a tool to check part of its promise, inside the sandbox of [ADR-0021](docs/decisions/0021-diseno-del-sandbox.md). Contract: [`docs/trials.md`](docs/trials.md).

1. **Propose a definition by PR:** `trials/<id>/definition.json`, plus any helper files it mounts (for example a test MCP server of your own). It must use the catalog entry's `repo_url` and `verification.commit_sha` (rule T2) and the pinned sandbox image. `promise_part` says which part of the promise it tests and which part it does not. Steps run without a shell and without network. Mark a step `compare: true` only if its output must be identical between runs.
2. **Run it.** After the definition is on `main`, someone with write access runs `gh workflow run trial.yml -f tool_id=<id>`. Isolation canaries run first; if any fails, no step runs.
3. **Record it.** Download the record with `gh run download <run_id>`, copy it to `trials/<id>/` and propose it by PR. CI validates it with `validate-trials`.
4. **Reproduce it.** A second run with the same `definition_sha256` must give the same exit codes and output hashes in every `compare: true` step.

v1 limits: Linux and Node only (`npm ci`), no network while the tool runs, no interactive steps.

## 4. Human verdicts

The verdict answers one question: **does the tool keep the promise recorded in the entry?** It is a person's judgment, never an agent's ([ADR-0003](docs/decisions/0003-modelo-de-verificacion.md)).

| Status | Meaning |
|---|---|
| `untested` | Default. No judgment yet. |
| `fulfilled` | It keeps the promise. Requires `completed` evidence. |
| `partial` | It keeps part of it; `notes` says which part. Requires `completed` evidence. |
| `not_fulfilled` | Tried, and it does not keep the promise. |
| `rejected` | Discarded without a full trial (license, security finding, abandoned); `notes` says why. |

- `decided_by` (your GitHub handle), `decided_at` and `notes` are mandatory for any status other than `untested`.
- **You open the pull request for your own verdict.** CI (`verdict-author`) fails a PR that adds or changes a verdict whose `decided_by` is not the PR author, or that removes someone else's verdict ([ADR-0025](docs/decisions/0025-decided-by-verificable.md)).
- Write `notes` as what you did and what happened: the version, the use case, the result.
- Test third-party code only in an isolated environment (throwaway project, container or VM). A verdict can also come from **real, ongoing use** of a tool you already rely on. In that case `notes` records how you use it and since when ([ADR-0014](docs/decisions/0014-cierre-fase-1-sin-veredicto.md)).
- An agent may transcribe your words into `notes`, but it never decides the verdict or writes one on your behalf. With Claude Code, dictate it with **`/verdict <id>`**: it asks for the status, the exact notes, your GitHub handle and the date, checks rules R1, R2, R6 and R7, and rewrites the whole entry through the hook. Only the `verdict` lines change.
- If the verdict rests on a sandbox trial, `notes` cites the record (`trials/<id>/<file>.json`) and its `run_id`.
- The `archived` evidence matters too: an archived repository can be `fulfilled` only if `notes` mentions the archiving (rule R6).

## 5. Dependencies

Every direct dependency is recorded in [`docs/dependencies.md`](docs/dependencies.md) **before** it is added, with:

- its **purpose**;
- its **license**, which must be compatible with Apache-2.0;
- **maintenance evidence** with a date (for example, last push, archived or not, open issues);
- the **alternatives** considered and why they were rejected.

Prefer the standard library and dependencies that are already there. A supply-chain trust tool should practise what it checks: archived or unmaintained dependencies are not accepted.

## 6. Licenses

- **Code, configuration and documentation:** Apache-2.0 ([`LICENSE`](LICENSE)).
- **Catalog data (`catalog/`):** CC-BY-4.0 ([`LICENSE-DATA`](LICENSE-DATA)).

By contributing you agree that your contribution is licensed under the license of the part you changed (inbound = outbound). Do not paste third-party text (video transcripts, README sections) into catalog entries; paraphrase it.

## 7. Pull requests: what checks what

| Stage | What it checks | Deterministic? |
|---|---|---|
| Claude Code hook (`bin/trustfold hook claude`) | Every Write to `catalog/`: schema, U1, cross rules R1–R7, unique `id`, exact `catalog/tools/<id>.yaml` path; blocks partial edits | Yes |
| git pre-commit (`scripts/git-hooks/pre-commit`) | The **staged** catalog, with the same validator; stray files under `catalog/`; warns if `progress.md` is untouched | Yes |
| `go test ./...` | Validator fixtures, schema ↔ contract coherence (ADR-0011/0015), evidence mapping on recorded Scorecard outputs | Yes |
| CI (`.github/workflows/ci.yml`, on Linux, macOS and Windows; macOS is informational, not required, ADR-0026) | Builds from source (ADR-0016), `go test`, `validate`, that every invalid fixture is rejected, and that `list`/`show`/`search`/`validate` stay under 100 ms; actions pinned by SHA | Yes |
| `verdict-author` (`pull_request_target`: checker and workflow from the base branch, PR catalog read as data) | Every verdict the PR adds or changes names the PR author in `decided_by`, and only a verdict's decider may change or remove it (ADR-0025) | Yes |
| `verifier` subagent | That the evidence block is coherent and was produced by `verify`, not edited | No (review) |
| `curator` subagent | Principles and no-goals in `CLAUDE.md`, a faithful promise, no invented data, no duplicates | No (review) |
| A person | The verdict, and approving the merge | — |

Before opening a PR:

- `go test ./...` passes;
- `bin/trustfold validate` passes;
- architecture changes come with an ADR in `docs/decisions/` (see [`docs/governance.md`](docs/governance.md) for which decisions need one).

**`main` takes changes through a pull request with the CI green.** The CI runs on every pull request and on every push to `main`, and it never runs code from tools in the catalog ([ADR-0017](docs/decisions/0017-alcance-fase-2.md)). GitHub enforces it ([ADR-0018](docs/decisions/0018-repositorio-publico.md)): `main` is protected, the three `test (*)` checks must pass on an up-to-date branch, the rule applies to administrators too, and force pushes and branch deletion are blocked. A red CI on `main` is fixed before anything else.
