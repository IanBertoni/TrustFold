# Schema del catálogo — fuente de verdad

- **Versión del schema:** `0.2.0` (Fase 1). Historial: 0.1.0 (Fase 0) → 0.2.0 regla U1 de URL verificable ([ADR-0010](decisions/0010-urls-verificables.md)).
- **Estado:** este documento **es** el contrato. El validador (`internal/catalog/catalog.schema.json` + reglas R4/R5 en Go) se mantiene en coherencia con este documento mediante los tests anclados de [ADR-0011](decisions/0011-coherencia-schema-validador.md). Si el validador y este documento discrepan, manda este documento y el validador es un bug.
- **Formato con anclas (ADR-0011):** reglas como `N. **Rk:**`, tipos como `### Uk:`, campos en backticks en la primera celda, `sí`/`no` en la tercera, valores de enum en backticks. Si cambia el formato, los tests de coherencia fallan a propósito.
- Cualquier cambio a este archivo requiere un ADR y subir `schema_version`.

## Formato y ubicación

- Una entrada por archivo: `catalog/tools/<id>.yaml`.
- Codificación UTF-8, YAML 1.2, sin anclas ni alias.
- `<id>` del nombre de archivo == campo `id`.
- **No se permiten campos no definidos aquí** (`additionalProperties: false`).

## Tipos

### U1: URL verificable

Aplica a `repo_url` y a `source.url` cuando no es `null`. Una URL cumple U1 si:

1. Empieza por `https://`.
2. El host está en minúsculas y solo usa `[a-z0-9.-]`, con puerto opcional (`:443`). Sin usuario ni contraseña.
3. No contiene espacios ni los caracteres `<`, `>`, `{`, `}` (marcadores de plantilla).
4. El host **no** es un nombre reservado para ejemplos o pruebas (RFC 2606 / RFC 6761): `example.com`, `example.net`, `example.org` (y subdominios), los TLD `.example`, `.test`, `.invalid` y `.localhost`, ni `localhost`.

U1 garantiza que la URL **no es un marcador**. Que **existe** lo garantiza la verificación, no el validador.

## Campos

### Raíz

| Campo | Tipo | Oblig. | Reglas |
|---|---|---|---|
| `schema_version` | string | sí | SemVer. Debe ser `0.2.0` mientras rija esta versión. |
| `id` | string | sí | kebab-case `^[a-z0-9]+(-[a-z0-9]+)*$`, único en el catálogo, ≤ 64 caracteres. |
| `name` | string | sí | Nombre legible, 1–80 caracteres. |
| `repo_url` | string (URL) | sí | URL canónica del repositorio. Debe cumplir **U1** (ver "Tipos"). Proceso: debe haberse comprobado que existe (paso 2 de la verificación); jamás inventada ni deducida. |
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
| `url` | string (URL) \| null | sí | URL real del contenido; si no es `null`, cumple **U1**. Si no se conserva, `null`. **Nunca inventada.** |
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

## Ejemplo (datos reales: TrustFold describiéndose a sí mismo, sin evidencia todavía)

El ejemplo debe validar siempre con las mismas reglas que el catálogo (principio 8), así que no usa marcadores.

```yaml
schema_version: "0.2.0"
id: trustfold
name: TrustFold
repo_url: "https://github.com/IanBertoni/TrustFold"
kind: cli
compatible_agents: [claude-code]
tags: [mcp, supply-chain]
added_at: 2026-12-06
source:
  platform: direct
  url: null            # descubierto directamente, sin contenido de origen: null, nunca inventado
  author: null
  seen_at: 2026-12-06
promise: "Cataloga herramientas para agentes de IA con evidencia automática de salud técnica y un veredicto humano sobre si cumplen lo que prometen."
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
