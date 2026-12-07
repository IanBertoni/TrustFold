# TrustFold

**A verified toolbox and trust layer for AI agent tools: MCP servers, Claude Code plugins and skills.** Every entry pairs automated supply-chain evidence (activity, license, security, quality) with a human verdict on whether the tool keeps the promise of the video or post that made it popular.

> **Status: Phase 1 complete.** On `main`: the catalog validator (`trustfold validate`, also run as a Claude Code hook and a git pre-commit hook) and evidence collection (`trustfold verify`: OpenSSF Scorecard v5.7.0, binary checked against a pinned SHA-256, plus GitHub API facts). A verification takes 5–60 s and about 77 GitHub API calls, so one token allows roughly 60–70 verifications per hour. The catalog has its first two entries, with evidence but no human verdict yet (`verdict: untested`). The read-only CLI (`trustfold list`, `show <id>`, `search <query>`, each with `--json`) shows the catalog and never writes it. See [`progress.md`](progress.md).

## Why

Developers discover MCP servers, plugins and repos on YouTube, Instagram and TikTok faster than they can check them. Coding agents such as Claude Code and Cursor pick up external tools with no shared trust criteria. TrustFold keeps a portable, personal catalog that records, for each tool:

- **Evidence** produced by tools, pinned to a commit and a date.
- **A verdict** from a human: did it do what it promised?

The two never mix. A high security score is not a recommendation ([ADR-0003](docs/decisions/0003-modelo-de-verificacion.md)).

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
| Catalog format | One YAML file per tool, contract in [`docs/schema.md`](docs/schema.md) (v0.3.0); entries holding a recognizable credential are rejected; URLs must be real, never placeholders ([ADR-0010](docs/decisions/0010-urls-verificables.md)) |
| Implementation language | Go, for the schema validator and the read-only CLI; chosen after a trial that passed its performance and conformance criteria ([ADR-0006](docs/decisions/0006-lenguaje-de-implementacion.md)) |
| Validator ↔ contract | The JSON Schema is maintained by hand and kept in sync with `docs/schema.md` by tests that fail on any divergence ([ADR-0011](docs/decisions/0011-coherencia-schema-validador.md)) |
| Catalog writes | Only whole-entry writes that pass the validator; partial edits are blocked; the git pre-commit hook re-validates what is committed ([ADR-0012](docs/decisions/0012-escritura-en-catalogo.md)) |
| Evidence engine | OpenSSF Scorecard (pinned CLI version) plus GitHub API facts in Phase 1; an MCP-specific scanner is deferred to Phase 2. Engines run on demand, never in the pre-commit hook ([ADR-0008](docs/decisions/0008-motores-de-evidencia.md)) |
| Evidence mapping | Findings are risk-weighted (Critical/High checks below 10, Medium/Low below 5) and quote Scorecard's own wording; the mapping version is recorded with the evidence. `verify` prints the evidence and never edits the catalog ([ADR-0013](docs/decisions/0013-mapeo-scorecard.md)) |
| Agent exposure (MVP) | Catalog files + read-only CLI + Claude Code plugin; MCP server later ([ADR-0004](docs/decisions/0004-mvp-capa-de-exposicion.md)) |
| Name | TrustFold, formerly `Tool-trust` ([ADR-0005](docs/decisions/0005-renombre-trustfold.md)) |

## Repository layout

```
CLAUDE.md              agent memory: principles, rules, repo map
progress.md            live status board
docs/                  architecture, schema (source of truth), verification model, glossary, ADRs
.claude/               dogfooded agent layer: /add-tool, /verify, /session-end,
                       read-only verifier + curator subagents, catalog validation hook
cmd/trustfold/         CLI entry point (today: `validate`, `verify` and the Claude Code hook mode)
internal/validator/    validator, its JSON Schema and test fixtures
internal/evidence/     Scorecard + GitHub API evidence, its mapping and recorded Scorecard outputs
scripts/               versioned Claude Code hook and git pre-commit hook
spikes/                throwaway trials kept as reference, not production code
catalog/tools/         catalog entries, one YAML file per tool
```

## Build and validate

Requires Go. Once per clone:

```
go build -trimpath -ldflags="-s -w" -o bin/trustfold ./cmd/trustfold
git config core.hooksPath scripts/git-hooks
```

`bin/trustfold validate` checks `catalog/tools/`. `go test ./...` runs the validator and evidence tests, including the schema ↔ contract coherence tests.

To collect evidence, install [OpenSSF Scorecard v5.7.0](https://github.com/ossf/scorecard/releases/tag/v5.7.0) (on `PATH` or via `TRUSTFOLD_SCORECARD`) and provide a GitHub token:

```
export GITHUB_AUTH_TOKEN="$(gh auth token)"
bin/trustfold verify https://github.com/<owner>/<repo>
```

It prints a `verification:` block (exit 0 `completed`, 1 `failed`, 2 no evidence). Only `github.com` repositories are supported in Phase 1.

## Documentation

Internal documentation is written in Spanish: [architecture](docs/architecture.md) · [schema](docs/schema.md) · [verification](docs/verification.md) · [glossary](docs/glossary.md) · [decisions](docs/decisions/).

## License

- **Code, configuration and documentation:** [Apache-2.0](LICENSE).
- **Catalog data (`catalog/`):** [CC-BY-4.0](LICENSE-DATA). Suggested attribution: *"TrustFold catalog, https://github.com/IanBertoni/TrustFold, CC-BY-4.0"*, noting any changes you made.

Verdicts in the catalog are attributed human opinions, not guarantees.
