# Schema del catálogo — fuente de verdad

- **Versión del schema:** `0.1.0` (borrador, Fase 0)
- **Estado:** este documento **es** el contrato. El validador de Fase 1 (JSON Schema + reglas cruzadas) se genera a partir de aquí. Si el validador y este documento discrepan, manda este documento y el validador es un bug.
- Cualquier cambio a este archivo requiere un ADR y subir `schema_version`.

## Formato y ubicación

- Una entrada por archivo: `catalog/tools/<id>.yaml`.
- Codificación UTF-8, YAML 1.2, sin anclas ni alias.
- `<id>` del nombre de archivo == campo `id`.
- **No se permiten campos no definidos aquí** (`additionalProperties: false`).

## Campos

### Raíz

| Campo | Tipo | Oblig. | Reglas |
|---|---|---|---|
| `schema_version` | string | sí | SemVer. Debe ser `0.1.0` mientras rija esta versión. |
| `id` | string | sí | kebab-case `^[a-z0-9]+(-[a-z0-9]+)*$`, único en el catálogo, ≤ 64 caracteres. |
| `name` | string | sí | Nombre legible, 1–80 caracteres. |
| `repo_url` | string (URL) | sí | `https://`, URL canónica del repositorio. **Debe existir y haber sido comprobada**; jamás inventada ni deducida. |
| `kind` | enum | sí | `mcp-server` · `claude-code-plugin` · `skill` · `subagent` · `cli` · `library` · `other` |
| `compatible_agents` | lista de string | no | Valores libres en minúscula, ej. `claude-code`, `cursor`. Declarado por la fuente o el README, no supuesto. |
| `tags` | lista de string | no | kebab-case, ≤ 10 elementos. |
| `added_at` | fecha | sí | ISO 8601 `YYYY-MM-DD`. |
| `source` | objeto | sí | Ver abajo. |
| `promise` | string | sí | Ver abajo. |
| `verification` | objeto | sí | Ver abajo. |
| `verdict` | objeto | sí | Ver abajo. |

### `source`: dónde se descubrió la herramienta

| Campo | Tipo | Oblig. | Reglas |
|---|---|---|---|
| `platform` | enum | sí | `youtube` · `instagram` · `tiktok` · `x` · `linkedin` · `blog` · `direct` · `other` |
| `url` | string (URL) \| null | sí | URL real del contenido. Si no se conserva, `null`. **Nunca inventada.** |
| `author` | string \| null | sí | Autor o canal tal como aparece en la fuente; `null` si se desconoce. |
| `seen_at` | fecha | sí | `YYYY-MM-DD`. |

### `promise`: qué prometía la fuente

String de 1–500 caracteres. Paráfrasis fiel de lo que la fuente afirma que hace la herramienta, en una o dos frases verificables ("convierte X en Y", "reduce Z"). No es la opinión del curador.

### `verification`: evidencia automática (solo la escriben herramientas)

| Campo | Tipo | Oblig. | Reglas |
|---|---|---|---|
| `status` | enum | sí | `pending` · `completed` · `failed` |
| `checked_at` | fecha-hora \| null | sí | ISO 8601 UTC. `null` sii `status = pending`. |
| `commit_sha` | string \| null | sí | SHA completo (40 hex) del commit evaluado. `null` sii `status = pending`. |
| `engines` | lista de objeto | sí | Puede estar vacía sii `status = pending`. Cada elemento: `name` (string), `version` (string). |
| `evidence` | objeto | sí | Ver abajo. Todos sus subcampos pueden ser `null` (= no evaluado). |

`verification.evidence`:

| Subcampo | Contenido |
|---|---|
| `activity` | `last_commit_at` (fecha-hora), `archived` (bool), `open_issues` (int ≥ 0), `contributors_90d` (int ≥ 0) |
| `license` | `spdx_id` (string SPDX o `NOASSERTION`), `osi_approved` (bool) |
| `security` | `score` (número) \| null, `score_scale` (string, ej. `"0-100"`), `engine` (string, debe aparecer en `engines`), `findings` (lista de `{severity: low|medium|high|critical, summary: string}`) |
| `quality` | `has_tests` (bool), `has_ci` (bool), `has_readme` (bool), `latest_release` (string) \| null |

### `verdict`: juicio humano (solo lo escribe una persona)

| Campo | Tipo | Oblig. | Reglas |
|---|---|---|---|
| `status` | enum | sí | `untested` · `fulfilled` · `partial` · `not_fulfilled` · `rejected` |
| `decided_by` | string \| null | sí | Identificador de la persona (handle de GitHub). `null` sii `status = untested`. |
| `decided_at` | fecha \| null | sí | `null` sii `status = untested`. |
| `notes` | string \| null | sí | Por qué. Obligatorio (no vacío) si `status ≠ untested`. |

Significado: `fulfilled` = cumple la promesa; `partial` = cumple una parte, explicada en `notes`; `not_fulfilled` = probada y no cumple; `rejected` = descartada sin probarla a fondo (abandonada, licencia incompatible, riesgo de seguridad), con el motivo en `notes`.

## Reglas cruzadas (invariantes)

El validador debe rechazar la entrada si se incumple cualquiera:

1. **R1:** `verdict.status ∈ {fulfilled, partial}` ⇒ `verification.status = completed`.
2. **R2:** `verdict.status ≠ untested` ⇒ `decided_by`, `decided_at` y `notes` no nulos ni vacíos.
3. **R3:** `verification.status = pending` ⇒ `checked_at`, `commit_sha` nulos y `engines` vacío. `completed`/`failed` ⇒ los tres presentes.
4. **R4:** `verification.evidence.security.engine`, si existe, aparece en `verification.engines[].name`.
5. **R5:** `id` coincide con el nombre del archivo y es único.
6. **R6:** `verification.evidence.activity.archived = true` ⇒ `verdict.status ∉ {fulfilled}` salvo que `notes` mencione explícitamente el archivado (cumple, pero hay que saber que no habrá mantenimiento).

## Ejemplo (plantilla; los `<...>` son marcadores, no datos)

```yaml
schema_version: "0.1.0"
id: example-tool
name: Example Tool
repo_url: "https://github.com/<owner>/<repo>"
kind: mcp-server
compatible_agents: [claude-code]
tags: [search]
added_at: 2026-12-06
source:
  platform: youtube
  url: null            # no se conservó el enlace: null, nunca inventado
  author: "<canal>"
  seen_at: 2026-12-01
promise: "Permite al agente buscar en la documentación local sin indexado previo."
verification:
  status: pending
  checked_at: null
  commit_sha: null
  engines: []
  evidence:
    activity: null
    license: null
    security: null
    quality: null
verdict:
  status: untested
  decided_by: null
  decided_at: null
  notes: null
```
