# Schema del catálogo — fuente de verdad

- **Versión del schema:** `0.3.0` (Fase 2). Historial: 0.1.0 (Fase 0) → 0.2.0 regla U1 de URL verificable ([ADR-0010](decisions/0010-urls-verificables.md)) → 0.3.0 regla R7, sin credenciales en la entrada ([ADR-0022](decisions/0022-r7-credenciales-en-texto-libre.md)).
- **Estado:** este documento **es** el contrato. El validador (`internal/validator/catalog.schema.json` + reglas R4, R5 y R7 en Go) se mantiene en coherencia con este documento mediante los tests anclados de [ADR-0011](decisions/0011-coherencia-schema-validador.md). Si el validador y este documento discrepan, manda este documento y el validador es un bug.
- **Formato con anclas (ADR-0011):** reglas como `N. **Rk:**`, tipos como `### Uk:`, campos en backticks en la primera celda, `sí`/`no` en la tercera, valores de enum en backticks. Si cambia el formato, los tests de coherencia fallan a propósito.
- Cualquier cambio a este archivo requiere un ADR. **Versionado SemVer sobre el conjunto de entradas válidas** ([ADR-0015](decisions/0015-evidencia-subcampos-opcionales.md)): si cambia qué entradas son válidas, se sube `schema_version` y se añaden fixtures (principio 8). Las aclaraciones y los cambios de formato que no cambian el resultado del validador no suben versión, pero deben probarlo (fixtures + catálogo).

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
| `schema_version` | string | sí | SemVer. Debe ser `0.3.0` mientras rija esta versión. |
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
| `evidence` | objeto | sí | Ver abajo. |

### `verification.evidence`

| Campo | Tipo | Oblig. | Reglas |
|---|---|---|---|
| `activity` | objeto \| null | sí | `null` = no evaluado. |
| `license` | objeto \| null | sí | `null` = no evaluado. |
| `security` | objeto \| null | sí | `null` = no evaluado. |
| `quality` | objeto \| null | sí | `null` = no evaluado. |

**Omitido = no evaluado** ([ADR-0015](decisions/0015-evidencia-subcampos-opcionales.md)): dentro de un subobjeto evaluado, un campo opcional ausente significa que no se pudo observar. Nunca se escribe `false`, `0` ni un valor plausible para algo no observado (ADR-0003). Por ejemplo, `has_tests` omitido no significa "sin tests".

### `verification.evidence.activity`

| Campo | Tipo | Oblig. | Reglas |
|---|---|---|---|
| `last_commit_at` | fecha-hora | no | ISO 8601. Último commit de la rama por defecto. |
| `archived` | bool | no | El repositorio está archivado (R6). |
| `open_issues` | int | no | ≥ 0. Solo issues, sin pull requests. |
| `contributors_90d` | int \| null | no | ≥ 0; `null` si no se calculó. |

### `verification.evidence.license`

| Campo | Tipo | Oblig. | Reglas |
|---|---|---|---|
| `spdx_id` | string | no | Identificador SPDX o `NOASSERTION`. |
| `osi_approved` | bool | no | Solo si se comprobó contra la lista de OSI; si no, se omite. |

### `verification.evidence.security`

| Campo | Tipo | Oblig. | Reglas |
|---|---|---|---|
| `score` | número \| null | sí | En la escala de `score_scale`, sin reescalar. |
| `score_scale` | string | sí | Escala del motor, p. ej. `"0-10"`. |
| `engine` | string | sí | Debe aparecer en `verification.engines[].name` (R4). |
| `findings` | lista de objeto | no | Ver `findings[]`. |

### `verification.evidence.security.findings[]`

| Campo | Tipo | Oblig. | Reglas |
|---|---|---|---|
| `severity` | enum | sí | `low` · `medium` · `high` · `critical` |
| `summary` | string | sí | No vacío. Texto del motor sin traducir (ADR-0013). |

### `verification.evidence.quality`

| Campo | Tipo | Oblig. | Reglas |
|---|---|---|---|
| `has_tests` | bool | no | Solo si se observó; si no, se omite. |
| `has_ci` | bool | no | Workflows de CI presentes. |
| `has_readme` | bool | no | README presente. |
| `latest_release` | string \| null | no | Etiqueta de la última release; `null` si no hay. |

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
7. **R7:** ningún valor de texto de la entrada, en cualquier campo y a cualquier profundidad, contiene una credencial con formato reconocible. Tipos: `github-token` (`ghp_`, `gho_`, `ghu_`, `ghs_`, `ghr_`), `github-pat` (`github_pat_`), `aws-access-key` (`AKIA`/`ASIA` + 16), `anthropic-key` (`sk-ant-`), `openai-key` (`sk-`), `slack-token` (`xoxb-` y similares), `google-api-key` (`AIza` + 35), `gitlab-pat` (`glpat-`), `npm-token` (`npm_` + 36), `private-key` (cabecera PEM `BEGIN … PRIVATE KEY`), `jwt` (`eyJ….eyJ….…`) y `url-credentials` (`esquema://usuario:contraseña@`). El error indica el campo y el tipo, **nunca el valor**. Un secreto sin formato reconocible no lo detecta esta regla: nunca pegues credenciales en una entrada.

## Ejemplo (datos reales: TrustFold describiéndose a sí mismo, sin evidencia todavía)

El ejemplo debe validar siempre con las mismas reglas que el catálogo (principio 8), así que no usa marcadores.

```yaml
schema_version: "0.3.0"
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
