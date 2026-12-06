# TrustFold

**A verified toolbox and trust layer for AI agent tools: MCP servers, Claude Code plugins and skills.** Every entry pairs automated supply-chain evidence (activity, license, security, quality) with a human verdict on whether the tool keeps the promise of the video or post that made it popular.

> **Status: Phase 1 opened, no code yet.** The data contract, agent configuration and architecture decisions exist. There is no implementation code, no catalog entries and no CLI yet. Phase 1 starts with a blocking Go + JSON Schema trial. See [`progress.md`](progress.md).

## Why

Developers discover MCP servers, plugins and repos on YouTube, Instagram and TikTok faster than they can check them. Coding agents such as Claude Code and Cursor pick up external tools with no shared trust criteria. TrustFold keeps a portable, personal catalog that records, for each tool:

- **Evidence** produced by tools, pinned to a commit and a date.
- **A verdict** from a human: did it do what it promised?

The two never mix. A high security score is not a recommendation ([ADR-0003](docs/decisions/0003-modelo-de-verificacion.md)).

## What it is not

- Not a package manager: it never installs MCPs or plugins.
- Not a sandbox-free runner: it never executes third-party code outside a sandbox.
- Not an awesome-list: nothing enters the catalog without schema validation and verification.
- Not a security scanner: existing engines provide the evidence.

## Decisions so far

| | |
|---|---|
| Code license | Apache-2.0, in [`LICENSE`](LICENSE) ([ADR-0002](docs/decisions/0002-licencia.md)) |
| Catalog data license | CC-BY-4.0, in [`LICENSE-DATA`](LICENSE-DATA): reuse freely, credit TrustFold and say if you changed an entry ([ADR-0007](docs/decisions/0007-licencia-de-datos.md)) |
| Catalog format | One YAML file per tool, contract in [`docs/schema.md`](docs/schema.md) |
| Implementation language | Go, for the schema validator and the read-only CLI; adoption depends on a blocking one-day trial, with Python as the documented fallback ([ADR-0006](docs/decisions/0006-lenguaje-de-implementacion.md)) |
| Evidence engine | OpenSSF Scorecard (pinned CLI version) plus GitHub API facts in Phase 1; an MCP-specific scanner is deferred to Phase 2. Engines run on demand, never in the pre-commit hook ([ADR-0008](docs/decisions/0008-motores-de-evidencia.md)) |
| Agent exposure (MVP) | Catalog files + read-only CLI + Claude Code plugin; MCP server later ([ADR-0004](docs/decisions/0004-mvp-capa-de-exposicion.md)) |
| Name | TrustFold, formerly `Tool-trust` ([ADR-0005](docs/decisions/0005-renombre-trustfold.md)) |

## Repository layout

```
CLAUDE.md              agent memory: principles, rules, repo map
progress.md            live status board
docs/                  architecture, schema (source of truth), verification model, glossary, ADRs
.claude/               dogfooded agent layer: /add-tool, /verify, /session-end,
                       read-only verifier + curator subagents, schema-validation hook
catalog/tools/         catalog entries (from Phase 1)
```

## Documentation

Internal documentation is written in Spanish: [architecture](docs/architecture.md) · [schema](docs/schema.md) · [verification](docs/verification.md) · [glossary](docs/glossary.md) · [decisions](docs/decisions/).

## License

- **Code, configuration and documentation:** [Apache-2.0](LICENSE).
- **Catalog data (`catalog/`):** [CC-BY-4.0](LICENSE-DATA). Suggested attribution: *"TrustFold catalog, https://github.com/IanBertoni/TrustFold, CC-BY-4.0"*, noting any changes you made.

Verdicts in the catalog are attributed human opinions, not guarantees.
