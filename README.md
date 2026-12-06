# TrustFold

**A verified toolbox and trust layer for AI agent tools: MCP servers, Claude Code plugins and skills.** Every entry pairs automated supply-chain evidence (activity, license, security, quality) with a human verdict on whether the tool keeps the promise of the video or post that made it popular.

> **Status: Phase 0 (foundations).** The data contract, agent configuration and architecture decisions exist. There is no implementation code, no catalog entries and no CLI yet. See [`progress.md`](progress.md).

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
| License | Apache-2.0 ([ADR-0002](docs/decisions/0002-licencia.md)) |
| Catalog format | One YAML file per tool, contract in [`docs/schema.md`](docs/schema.md) |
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

Apache-2.0. The `LICENSE` file is pending ([progress.md](progress.md)).
