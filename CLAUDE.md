# TrustFold

**TrustFold es la caja de herramientas verificada para agentes de IA: cada MCP, plugin o skill del catálogo lleva evidencia técnica automática y un veredicto humano sobre si cumple lo que prometía.**

## Principios (no negociables)

1. **Evidencia ≠ veredicto.** Las herramientas producen `verification`; solo una persona escribe `verdict`. Un agente nunca pone un veredicto distinto de `untested`.
2. **Dogfooding.** Este repo se gestiona con la misma capa `.claude/` que TrustFold ofrecerá a terceros. Si algo no sirve aquí, no se ofrece fuera.
3. **Quien verifica no escribe.** El subagente `verifier` es de solo lectura. El `curator` también. Solo el agente principal escribe, y siempre bajo un hook.
4. **Ninguna escritura del catálogo sin validación de schema.** Sin excepciones ni rodeos.
5. **ADR antes que código.** Una decisión de arquitectura sin ADR en `docs/decisions/` no está tomada.
6. **La descripción es el descubrimiento.** El About de GitHub y el inicio del README contienen: MCP, Claude Code, AI agent tools, verified toolbox, trust layer, supply chain.

## No-goals

- No es un gestor de paquetes: no instala, actualiza ni configura MCPs o plugins en el entorno de nadie.
- No ejecuta código de terceros fuera de un sandbox.
- No es una awesome-list: nada entra al catálogo sin schema y verificación.
- No es un escáner de seguridad propio: usa motores existentes como fuente de evidencia.
- No es (todavía) un servidor MCP: ver ADR-0004.

## Mapa del repositorio

| Ruta | Qué es | Agente puede |
|---|---|---|
| `CLAUDE.md` | Esta memoria | Editar solo con confirmación |
| `progress.md` | Tablero de estado vivo | Leer al empezar; actualizar al terminar |
| `README.md` | Cara pública | Editar reflejando decisiones ya tomadas |
| `docs/schema.md` | **Contrato del catálogo (fuente de verdad)** | Editar solo con ADR + confirmación |
| `docs/architecture.md`, `verification.md`, `glossary.md` | Diseño | Editar |
| `docs/decisions/NNNN-*.md` | ADRs | Crear nuevos; los aceptados no se reescriben, se superan con otro ADR |
| `LICENSE`, `LICENSE-DATA` | Textos legales canónicos (Apache-2.0 código; CC-BY-4.0 datos) | **Nunca editar** |
| `catalog/tools/<id>.yaml` | Entradas (desde Fase 1) | Solo con **Write** vía `/add-tool`; Edit denegado |
| `.claude/settings.json` | Permisos y hooks | Editar solo con confirmación |
| `.claude/commands/` | `/add-tool`, `/verify`, `/session-end` | Editar con confirmación |
| `.claude/agents/` | `verifier` (solo lectura), `curator` (solo lectura) | Editar con confirmación |
| `.claude/skills/verification-procedure/` | Procedimiento de evidencia | Editar con confirmación |

## Contratos de datos

- Catálogo: [`docs/schema.md`](docs/schema.md) v0.1.0. Reglas cruzadas R1–R6 obligatorias.
- Modelo de verificación: [`docs/verification.md`](docs/verification.md) y ADR-0003.

## Decisiones vinculantes

**Regla dura: ninguna decisión registrada en un ADR puede revertirse, ignorarse ni contradecirse sin un ADR de supersesión nuevo que cite el original y explique el motivo.** Si una tarea choca con un ADR, el agente se detiene y lo señala; no improvisa. Los ADRs aceptados no se reescriben: solo se actualiza su línea de estado para enlazar el que los supera.

| ADR | Decisión | Estado |
|---|---|---|
| [0001](docs/decisions/0001-mision.md) | Misión y no-goals | Aceptada |
| [0002](docs/decisions/0002-licencia.md) | Código bajo Apache-2.0 | Aceptada (datos: ver 0007) |
| [0003](docs/decisions/0003-modelo-de-verificacion.md) | Evidencia automática ≠ veredicto humano | Aceptada |
| [0004](docs/decisions/0004-mvp-capa-de-exposicion.md) | MVP: catálogo + CLI + plugin; MCP después | Aceptada |
| [0005](docs/decisions/0005-renombre-trustfold.md) | Nombre TrustFold; About y topics | Aceptada |
| [0006](docs/decisions/0006-lenguaje-de-implementacion.md) | Validador y CLI en Go; JSON Schema como artefacto canónico; spike bloqueante | Aceptada |
| [0007](docs/decisions/0007-licencia-de-datos.md) | `catalog/` bajo CC-BY-4.0 (`LICENSE-DATA`) | Aceptada |
| [0008](docs/decisions/0008-motores-de-evidencia.md) | Scorecard (CLI) + API de GitHub en Fase 1; especialista MCP en Fase 2; motores fuera del pre-commit; API solo vía `api.scorecard.dev` | Aceptada |

Un ADR en estado "Propuesta" no es vinculante hasta que el director lo apruebe y pase a "Aceptada". Los ADRs nuevos se añaden a esta tabla.

## Workflow

1. **Al empezar:** leer `progress.md` (el hook SessionStart lo inyecta) y trabajar sobre "Siguiente".
2. **Durante:** decisiones nuevas, primero como ADR. Cambios de schema: ADR + `schema_version`.
3. **Al terminar:** `/session-end`. Actualiza `progress.md` como tablero, con una sola entrada de bitácora.
4. **Commits:** solo con aprobación explícita del director y con los hooks de validación pasando. Nunca `--no-verify`.
5. **Fase actual: 1, abierta pero sin código.** El primer trabajo es el spike bloqueante de ADR-0006. No se escribe código de la CLI ni se instalan dependencias hasta que el director apruebe el alcance de Fase 1 en `progress.md` y el spike pase.

## Prohibiciones duras

- **Nunca inventar URLs**, autores, fechas, scores ni SHAs. Lo no observado es `null`.
- **Nunca poner un veredicto positivo** (`fulfilled`/`partial`) sin `verification.status: completed`, ni poner veredicto alguno en nombre de una persona.
- **Nunca `git push --force`** (ni `-f` ni `--force-with-lease`), ni `git reset --hard`, ni saltarse hooks.
- Nunca escribir en `catalog/` con Bash (redirecciones, `sed -i`, scripts): solo con Write, para que el hook valide.
- Nunca ejecutar, clonar para ejecutar o instalar el código de una herramienta evaluada fuera de un sandbox.
- Nunca commitear ni pushear sin aprobación explícita.
