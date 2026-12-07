# ADR-0008 — Motores de evidencia: OpenSSF Scorecard + API de GitHub en Fase 1; especialista MCP en Fase 2

- **Estado:** Aceptada, 2026-12-06. Aprobado por: director (con condiciones; ver "Condiciones de aprobación"). **Superada en parte** por [ADR-0019](0019-especialista-mcp-tras-sandbox.md): `mcp-trust` deja de ser el candidato principal del especialista MCP (rechazado por mantenimiento).
- **Fecha:** 2026-12-06
- **Concreta:** ADR-0003 (los motores son intercambiables; TrustFold no escanea por sí mismo).
- **Relacionados:** ADR-0006 (Go), `docs/schema.md` (bloque `verification`).

## Contexto

El bloque `verification` debe ser **objetivo, reproducible y trazable** (`engines[].name/version`, `commit_sha`, `checked_at`). Hay que cubrir tres tipos de entrada: **paquete** (npm/PyPI), **repositorio** sin publicar y **servidor MCP**. La salida del motor se mapea de forma determinista al schema.

## Corrección de premisa: los motores no corren en pre-commit

El hook pre-commit **solo valida el schema**, offline y en milisegundos (ADR-0006). Los motores hacen llamadas de red y pueden tardar decenas de segundos por repositorio, así que se ejecutan **bajo demanda** (`trustfold verify`, `/verify`) y su resultado se congela en el YAML. Mezclarlos en el hook lo haría lento, dependiente de la red y no determinista, y se acabaría desactivando.

## Investigación (2026-12-06, búsqueda web; sin instalar nada)

| Herramienta | Qué se pudo confirmar | Qué **no** se pudo confirmar |
|---|---|---|
| **`forge verify`** | Hay **varios proyectos "forge" distintos** con un subcomando `verify`. El más cercano (`NetCore-Technologies/FORGE`) **ejecuta** los scripts lint/test/build del proyecto, lo que es incompatible con nuestro "no ejecutar código de terceros". Otro (`@codewithjuber/forgekit`) tiene `forge vet` como filtro previo a instalar. | **Ningún proyecto encontrado coincide con la descripción del brief** (registro de confianza + OSV + scripts de ciclo de vida). **No evaluable sin la URL exacta.** |
| **`mcp-trust`** (`SteveMonsway/mcp-trust`) | Escáner preflight específico de MCP. Clona sin ejecutar, aplica reglas regex y un ruleset Semgrep empaquetado. Decisiones `APPROVE` / `APPROVE_WITH_RESTRICTIONS` / `NEEDS_REVIEW` / `BLOCK`. CLI + GitHub Action, informes SARIF/HTML. Reglas de código solo para JS/TS/Python. Versión 0.5.3 en su benchmark de 452 servidores. **Ojo:** hay otro proyecto distinto con el mismo nombre (`saagpatel/mcp-trust`). | Licencia, lenguaje de implementación, salida JSON estable, número exacto de reglas (el brief dice 30 + 12). Versión 0.x, sin garantía de compatibilidad. |
| **HarnessKit** (`RealZST/HarnessKit`) | Es un **gestor** de skills, MCP, plugins y hooks entre agentes (app + CLI `hk`), con un módulo de auditoría: trust score 0–100 en tres niveles, **18 reglas** según su README (el brief dice 20). Licencia Apache-2.0 según un índice de terceros. | Definición de las reglas y fórmula del score: **no documentadas** en lo encontrado. Estabilidad de la salida de `hk audit`. |
| **OpenSSF Scorecard** (no estaba en el brief) | Proyecto de la OpenSSF (Linux Foundation). Evalúa repositorios con checks ponderados por riesgo (mantenimiento, licencia, CI, revisión de código, workflows peligrosos, dependencias fijadas, **vulnerabilidades vía OSV**…), score 0–10 por check y agregado. Salida JSON. CLI en Go. Acepta paquetes npm/PyPI y los resuelve a su repo. También tiene API pública con resultados del escaneo semanal. | Latencia real por repo (estimada en decenas de segundos; a medir). Hostname vigente de la API (aparecen `api.securityscorecards.dev` y `api.scorecard.dev`). |
| **OSV-Scanner** (no estaba en el brief) | De Google. Escanea lockfiles de un directorio con `--format json` y salida JSON estable dentro de la misma versión mayor. | No aporta nada que Scorecard no cubra ya con su check de vulnerabilidades; queda como reserva. |

## Criterios

1. Cobertura de paquete, repositorio y servidor MCP.
2. Determinismo de la salida (misma entrada y versión dan la misma salida).
3. Latencia (bajo demanda, no en hook).
4. Riesgo de dependencia de terceros (¿qué pasa si se abandona?).
5. Mapeabilidad al schema sin perder información.
6. Coste de mantenimiento del adaptador.
7. No ejecutar código del objetivo (principio de CLAUDE.md).

## Opciones evaluadas

| Opción | Cobertura (paq / repo / MCP) | Determinismo | Riesgo de abandono | Mapeo | Coste adaptador | Ejecuta código |
|---|---|---|---|---|---|---|
| **1. `forge verify`** | — | — | — | — | — | El candidato más cercano **sí** ejecuta |
| **2. `mcp-trust`** | Parcial / Sí / **Sí (especialista)** | Declarado determinista (regex + Semgrep) | Medio-alto: un mantenedor, v0.x | Bueno: decisión discreta + hallazgos (SARIF) | Medio | No (clona sin ejecutar) |
| **3. HarnessKit** | ? / Sí / Sí | Desconocido (fórmula no documentada) | Medio | **Malo**: un score opaco 0–100 no es evidencia trazable | Alto | Desconocido |
| **4. Combinación con adaptador** (p. ej. `forge` + `mcp-trust`) | Alta | La del peor motor | Se suma el riesgo de cada uno | Requiere normalizar | Alto desde el día uno | Depende |
| **5. Evidencia propia** (API de GitHub + API de OSV) | Sí / Sí / No | Alto | Bajo (APIs estables) | Total control | **Alto**: reimplementar lo que ya hace Scorecard | No |
| **6. OpenSSF Scorecard + API de GitHub** (propuesta nueva) | Sí (resuelve paquete a repo) / Sí / **No** (sin reglas específicas de MCP) | Alto con versión fijada | **Bajo**: OpenSSF/Linux Foundation, adopción amplia | Bueno: checks con nombre, score y nivel de riesgo | Bajo: un formato JSON | No |

## Decisión

**Fase 1: un solo motor de evaluación, OpenSSF Scorecard (CLI, versión fijada), más hechos de la API REST de GitHub.**
**Fase 2: añadir un especialista MCP**, con `mcp-trust` como candidato principal, tras un spike que confirme licencia, salida JSON estable y ausencia de ejecución.

Empezar con un motor, no con varios: el adaptador, el mapeo y la degradación se diseñan y prueban con un único formato. El segundo motor se añade cuando el contrato del adaptador está probado.

### Reparto de evidencia (Fase 1)

| Campo del schema | Fuente |
|---|---|
| `activity.last_commit_at`, `archived`, `open_issues` | API de GitHub (hechos crudos) |
| `activity.contributors_90d` | API de GitHub (`null` si no se puede calcular) |
| `license.spdx_id`, `osi_approved` | API de GitHub (`license.spdx_id`); `osi_approved` según la lista SPDX embebida en la CLI |
| `security.score`, `score_scale: "0-10"`, `engine: "ossf-scorecard"` | Score agregado de Scorecard, **sin reescalar** |
| `security.findings[]` | Cada check de Scorecard con score < umbral, mapeado como `{severity: <nivel de riesgo del check>, summary: "<check>: <motivo>"}` según una tabla fija versionada en el repo |
| `quality.has_ci`, `has_tests`, `has_readme`, `latest_release` | API de GitHub (árbol y releases) |
| `commit_sha` | El commit que evaluó Scorecard (se exige que coincida con el HEAD consultado a GitHub) |

## Estrategia de adaptación de salida

1. **Versión fijada:** la CLI declara la versión exacta de Scorecard soportada y la registra en `engines[].version`. Con otra versión, la CLI falla con un mensaje claro y no intenta interpretar.
2. **Tabla de mapeo versionada** (check, umbral, severidad) en el repo. Cambiarla es un cambio de contrato y exige un test con salidas grabadas.
3. **Tests con salidas grabadas** (golden files) de Scorecard: cualquier cambio de formato rompe un test, no el catálogo.
4. **El JSON crudo no se guarda en el YAML**, solo el resultado mapeado. La reproducibilidad la da la tupla (`commit_sha`, versión del motor, tabla de mapeo).

## Estrategia de degradación

| Situación | Resultado |
|---|---|
| Scorecard no instalado | `trustfold verify` se detiene antes de empezar, dice cómo instalarlo y no escribe nada |
| Scorecard falla o se agota el tiempo (p. ej. límite de la API de GitHub) | `verification.status: failed`; `engines` lista lo que corrió; `security: null`. Por R1, no puede haber veredicto positivo. El motivo se muestra en la CLI. |
| La API de GitHub no responde | `failed`; sin hechos de actividad no hay evidencia |
| Repo fuera de GitHub | Fase 1: `failed` con motivo "host no soportado" (Scorecard también soporta GitLab de forma parcial; se evalúa en Fase 2) |
| Servidor MCP (sin especialista en Fase 1) | Evidencia de repo normal, **más** una advertencia en el informe del `verifier`: "sin análisis específico MCP (tool poisoning, capacidades)". El humano lo tiene en cuenta en el veredicto |

**Nunca** se rellenan campos a mano para "completar" una verificación fallida.

## Alternativas descartadas

- **`forge verify`:** no evaluable. Ningún proyecto encontrado coincide con la descripción, y el candidato más cercano ejecuta scripts del proyecto. **Si el director aporta la URL exacta, se evalúa en el spike de Fase 2.**
- **HarnessKit como motor:** es un gestor de extensiones, no un motor de evidencia, y su score agregado no tiene fórmula documentada. Guardar un número opaco viola el requisito de evidencia trazable (ADR-0003). Puede reevaluarse si publica reglas y fórmula.
- **Combinar motores desde el inicio:** multiplica el coste del adaptador y el riesgo de abandono antes de tener un contrato probado.
- **Evidencia 100 % propia:** reimplementaría Scorecard peor y con más mantenimiento. Usamos la API de GitHub solo para hechos crudos.
- **`mcp-trust` en Fase 1:** es el mejor candidato para MCP, pero está en v0.x, tiene un mantenedor y su licencia y salida JSON están sin confirmar. Va a Fase 2 tras el spike.

## Consecuencias

- Requisito de usuario para `verify`: binario de Scorecard + token de GitHub (vale el de `gh auth token`). La CLI lo explica, no lo instala.
- La skill `verification-procedure` y `docs/verification.md` apuntan a este ADR.
- **Hueco conocido en Fase 1:** sin análisis específico de MCP. Se compensa con la advertencia del `verifier` y el veredicto humano.
- **Sin cambios de schema en Fase 1.** `score_scale` ya admite `"0-10"`. Si el mapeo exigiera un campo nuevo, va con ADR + subida de `schema_version`.

## Condiciones de aprobación (director, 2026-12-06)

**Hostname de la API pública de Scorecard: confirmado, `api.scorecard.dev`.**

Evidencia (2026-12-06):
- `https://api.scorecard.dev/projects/github.com/ossf/scorecard` → HTTP 200.
- `https://api.securityscorecards.dev/projects/github.com/ossf/scorecard` → HTTP 200 (sigue vivo).
- El README actual de `ossf/scorecard` (rama `main`) solo cita `api.scorecard.dev`, tanto para la REST API como para los badges.

Decisión: si TrustFold consulta la API pública, usa **solo `api.scorecard.dev`**. `api.securityscorecards.dev` se trata como nombre heredado y no se usa. Se reabre si la documentación oficial cambia de hostname o si `api.scorecard.dev` deja de responder.

Recordatorio: la integración de Fase 1 usa la **CLI** de Scorecard, no la API (cubre repos recién creados que el escaneo semanal no incluye). La API queda como optimización opcional para repos ya escaneados.

## Condición de supersesión

Reabrir con un ADR que cite este si:

1. Scorecard se archiva o deja de publicar releases durante 12 meses.
2. Un cambio de formato de Scorecard rompe el adaptador dos veces en 6 meses.
3. El spike de Fase 2 demuestra que un especialista MCP cubre también la evidencia de repositorio con mejor determinismo.
4. El director aporta la URL de `forge verify` y su evaluación supera a Scorecard en los criterios 1–7.
