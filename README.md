# TrustFold

**A verified toolbox and trust layer for AI agent tools: MCP servers, Claude Code plugins and skills.** Every entry pairs automated supply-chain evidence (activity, license, security, quality) with a human verdict on whether the tool keeps the promise of the video or post that made it popular.

> **Status: Phase 3 complete** ([ADR-0028](docs/decisions/0028-cierre-fase-3.md)): Claude Code plugin with release binaries, five catalog entries, three human verdicts. On `main`:
> - **Catalog validator** (`trustfold validate`), also run as a Claude Code hook, as a git pre-commit hook and in CI.
> - **Evidence collection** (`trustfold verify`): OpenSSF Scorecard v5.7.0 (binary checked against a pinned SHA-256) plus GitHub API facts.
> - **Sandbox trials:** a GitHub Actions workflow runs a tool in a container with no network, after isolation canaries that must all pass. Each run leaves a reproducible record in [`trials/`](trials/).
> - **Read-only CLI** (`list`, `show`, `search`, each with `--json`).
>
> The catalog has five entries with evidence; three have a human verdict, all `partial`: **MCP Inspector** (backed by sandbox trials), **Playwright MCP** and **Context7** (backed by the maintainer's own use). For MCP Inspector, its scriptable CLI client was tested in the sandbox three times with identical results; its web UI and terminal UI were not tested. See [`progress.md`](progress.md).

## Why

Developers discover MCP servers, plugins and repos on YouTube, Instagram and TikTok faster than they can check them. Coding agents such as Claude Code and Cursor pick up external tools with no shared trust criteria. TrustFold keeps a portable catalog that records, for each tool:

- **Evidence** produced by tools, pinned to a commit and a date.
- **A verdict** from a human: did it do what it promised?

The two never mix. A high security score is not a recommendation, and an agent never writes a verdict ([ADR-0003](docs/decisions/0003-modelo-de-verificacion.md)).

## What it is not

- Not a package manager: it never installs MCPs or plugins.
- Not a sandbox-free runner: it never executes third-party code outside a sandbox.
- Not an awesome-list: nothing enters the catalog without passing schema validation, and every entry records its verification status (pending evidence cannot carry a positive verdict).
- Not a security scanner: existing engines provide the evidence.

## Decisions so far

| | |
|---|---|
| Code license | Apache-2.0, in [`LICENSE`](LICENSE) ([ADR-0002](docs/decisions/0002-licencia.md)) |
| Catalog data license | CC-BY-4.0, in [`LICENSE-DATA`](LICENSE-DATA): reuse freely, credit TrustFold and say if you changed an entry ([ADR-0007](docs/decisions/0007-licencia-de-datos.md)) |
| Catalog format | One YAML file per tool, contract in [`docs/schema.md`](docs/schema.md) (v0.3.0). Entries that contain a recognizable credential are rejected. URLs must be real, never placeholders ([ADR-0010](docs/decisions/0010-urls-verificables.md), [ADR-0022](docs/decisions/0022-r7-credenciales-en-texto-libre.md)) |
| Implementation language | Go, for the schema validator and the CLI. Chosen after a trial that passed its performance and conformance criteria ([ADR-0006](docs/decisions/0006-lenguaje-de-implementacion.md)) |
| Validator ↔ contract | The JSON Schema is maintained by hand and kept in sync with `docs/schema.md` by tests that fail on any divergence ([ADR-0011](docs/decisions/0011-coherencia-schema-validador.md)) |
| Catalog writes | Only whole-entry writes that pass the validator; partial edits are blocked. The git pre-commit hook and CI re-validate everything ([ADR-0012](docs/decisions/0012-escritura-en-catalogo.md)) |
| Evidence engine | OpenSSF Scorecard (pinned CLI version) plus GitHub API facts. Engines run on demand, never in the pre-commit hook ([ADR-0008](docs/decisions/0008-motores-de-evidencia.md)). An MCP-specific scanner has no viable candidate yet: `mcp-trust` was rejected as unmaintained ([ADR-0019](docs/decisions/0019-especialista-mcp-tras-sandbox.md), [ADR-0023](docs/decisions/0023-cierre-fase-2.md)) |
| Evidence mapping | Findings are risk-weighted (Critical/High checks below 10, Medium/Low below 5) and quote Scorecard's own wording; the mapping version is recorded with the evidence. `verify` prints the evidence and never edits the catalog ([ADR-0013](docs/decisions/0013-mapeo-scorecard.md)) |
| Sandbox | Disposable GitHub Actions VM. Dependencies are fetched without running tool code; the tool then runs in a hardened container with no network, after isolation canaries that fail closed. Records are validated and proposed by pull request ([ADR-0021](docs/decisions/0021-diseno-del-sandbox.md), [`docs/trials.md`](docs/trials.md)) |
| Human verdicts | Written only by a person, never by an agent. A verdict must cite its evidence: a sandbox trial or real ongoing use ([ADR-0014](docs/decisions/0014-cierre-fase-1-sin-veredicto.md)) |
| Repository | Public; `main` accepts changes only through pull requests with green CI ([ADR-0018](docs/decisions/0018-repositorio-publico.md)) |
| Agent exposure (MVP) | Catalog files + read-only CLI + Claude Code plugin (Phase 3). An MCP server comes later ([ADR-0004](docs/decisions/0004-mvp-capa-de-exposicion.md), [ADR-0024](docs/decisions/0024-alcance-fase-3.md)) |
| Name | TrustFold, formerly `Tool-trust` ([ADR-0005](docs/decisions/0005-renombre-trustfold.md)) |

## Use it from Claude Code (plugin)

```
/plugin marketplace add IanBertoni/TrustFold
/plugin install trustfold@trustfold
```

Then ask Claude things like *"which MCP server should I use for browser automation, and is it verified?"*. The plugin's `trustfold` skill runs the read-only CLI (`list`, `show`, `search`) against the catalog bundled with the plugin. No Go needed: on first use it downloads the release binary for your OS to `~/.cache/trustfold/` and checks its SHA-256 against the hash pinned in the plugin before every run ([ADR-0027](docs/decisions/0027-plugin-y-binarios-en-releases.md)). Requires `bash`, `curl` and `sha256sum` or `shasum` (on Windows, the Git Bash that Claude Code already uses). `claude plugin update trustfold@trustfold` brings the latest catalog.

## Repository layout

```
CLAUDE.md              agent memory: principles, rules, repo map
progress.md            live status board
.claude-plugin/        Claude Code marketplace + plugin manifests (the repo root is the plugin)
plugin/                plugin skill and its runner (downloads and checks the release binary)
docs/                  architecture, schema (source of truth), verification model, trials contract, glossary, ADRs
.claude/               dogfooded agent layer: /add-tool, /verify, /session-end,
                       read-only verifier + curator subagents, catalog validation hook
.github/workflows/     ci.yml (build, tests, validation, sandbox self-tests on 3 OSes), trial.yml (sandbox trials),
                       release.yml (binaries per OS on a v* tag)
cmd/trustfold/         CLI: validate, validate-trials, list, show, search, verify and the Claude Code hook mode
internal/validator/    validator, its JSON Schemas (catalog and trials) and test fixtures
internal/evidence/     Scorecard + GitHub API evidence, its mapping and recorded Scorecard outputs
scripts/               Claude Code hook, git pre-commit hook and the sandbox harness
catalog/tools/         catalog entries, one YAML file per tool
trials/                sandbox trial definitions and their run records
spikes/                throwaway trials kept as reference, not production code
```

## Build and validate

Requires Go. Once per clone:

```
go build -trimpath -ldflags="-s -w" -o bin/trustfold ./cmd/trustfold
git config core.hooksPath scripts/git-hooks
```

`bin/trustfold validate` checks `catalog/tools/`, and `bin/trustfold validate-trials` checks `trials/`. `go test ./...` runs the validator, CLI and evidence tests, including the schema ↔ contract coherence tests.

To read the catalog:

```
bin/trustfold list                # id, name, source, verification and verdict status
bin/trustfold search inspector    # by id, name, promise or tags
bin/trustfold show mcp-inspector  # the full entry, evidence and verdict included
```

From any other directory, point `TRUSTFOLD_CATALOG` at a checkout's catalog: `TRUSTFOLD_CATALOG=/path/to/TrustFold/catalog/tools trustfold list`.

To collect evidence, install [OpenSSF Scorecard v5.7.0](https://github.com/ossf/scorecard/releases/tag/v5.7.0) (on `PATH` or via `TRUSTFOLD_SCORECARD`) and provide a GitHub token:

```
export GITHUB_AUTH_TOKEN="$(gh auth token)"
bin/trustfold verify https://github.com/<owner>/<repo>
```

It prints a `verification:` block (exit 0 `completed`, 1 `failed`, 2 no evidence). Only `github.com` repositories are supported.

## Sandbox trials

A trial checks part of a tool's promise by running the tool. Someone with write access starts it with `gh workflow run trial.yml -f tool_id=<id>`, using the definition in `trials/<id>/definition.json`. The run record (commands, exit codes, output hashes, isolation checks, link to the run) is downloaded and proposed by pull request. Two runs reproduce each other when every step marked `compare` has the same exit code and output hashes. Contract and limits (Linux and Node only, no network): [`docs/trials.md`](docs/trials.md).

## Documentation

Internal documentation is written in Spanish: [architecture](docs/architecture.md) · [schema](docs/schema.md) · [verification](docs/verification.md) · [trials](docs/trials.md) · [glossary](docs/glossary.md) · [decisions](docs/decisions/).

**In English:** [key decisions in one page](docs/decisions/summary-en.md).

## License

- **Code, configuration and documentation:** [Apache-2.0](LICENSE).
- **Catalog data (`catalog/`):** [CC-BY-4.0](LICENSE-DATA). Suggested attribution: *"TrustFold catalog, https://github.com/IanBertoni/TrustFold, CC-BY-4.0"*, noting any changes you made.

Verdicts in the catalog are attributed human opinions, not guarantees.
