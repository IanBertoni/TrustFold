# TrustFold

**TrustFold es la caja de herramientas verificada para agentes de IA: cada MCP, plugin o skill del catálogo lleva evidencia técnica automática y un veredicto humano sobre si cumple lo que prometía.**

## Principios (no negociables)

1. **Evidencia ≠ veredicto.** Las herramientas producen `verification`; solo una persona escribe `verdict`. Un agente nunca pone un veredicto distinto de `untested`.
2. **Dogfooding.** Este repo se gestiona con la misma capa `.claude/` que TrustFold ofrecerá a terceros. Si algo no sirve aquí, no se ofrece fuera.
3. **Quien verifica no escribe.** El subagente `verifier` es de solo lectura. El `curator` también. Solo el agente principal escribe, y siempre bajo un hook.
4. **Ninguna escritura del catálogo sin validación de schema.** Sin excepciones ni rodeos.
5. **ADR antes que código, para decisiones de Nivel A.** Los niveles A/B/C los define [ADR-0009](docs/decisions/0009-niveles-de-decision.md). Una decisión de Nivel A sin ADR no está tomada. Las de Nivel B se registran en [`derivations.md`](docs/decisions/derivations.md) **antes** de actuar. Antes de escalar al director, aplicar el protocolo de [`docs/governance.md`](docs/governance.md).
6. **La descripción es el descubrimiento.** El About de GitHub y el inicio del README contienen: MCP, Claude Code, AI agent tools, verified toolbox, trust layer, supply chain.
7. **Ninguna dependencia sin registro.** Cada dependencia directa se anota en [`docs/dependencies.md`](docs/dependencies.md) antes de añadirla, con propósito, licencia compatible con Apache-2.0, evidencia de mantenimiento con fecha y alternativas descartadas.
8. **Ningún cambio de schema sin fixtures.** Todo cambio en `docs/schema.md` trae al menos un fixture válido y uno inválido por cada regla afectada. El ejemplo de `schema.md` siempre valida.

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
| `CONTRIBUTING.md` | Guía pública de contribución (setup, `/add-tool`, `verify`, veredictos, dependencias, licencias, PRs) | Mantener coherente con ADRs y `main` |
| `docs/schema.md` | **Contrato del catálogo (fuente de verdad)** | Editar solo con ADR + confirmación |
| `docs/architecture.md`, `verification.md`, `glossary.md` | Diseño | Editar |
| `docs/governance.md` | Protocolo de derivación (fuentes, precedencia, clasificación) | Editar solo con confirmación (Nivel A) |
| `docs/dependencies.md` | Registro de dependencias directas | Añadir antes de cada dependencia nueva |
| `docs/decisions/derivations.md` | Registro de derivaciones y decisiones de Nivel B | Añadir entradas; nunca borrarlas |
| `docs/decisions/NNNN-*.md` | ADRs | Crear nuevos; los aceptados no se reescriben, se superan con otro ADR |
| `LICENSE`, `LICENSE-DATA` | Textos legales canónicos (Apache-2.0 código; CC-BY-4.0 datos) | **Nunca editar** |
| `catalog/tools/<id>.yaml` | Entradas (desde Fase 1) | Solo con **Write** de la entrada completa vía `/add-tool`; el hook valida con el binario y bloquea Edit/MultiEdit (ADR-0012) |
| `cmd/trustfold/`, `internal/validator/` | Validador de producción (`trustfold validate`, `trustfold hook claude`) y su JSON Schema | Requiere aprobación (`ask`); tests en verde; cambios de reglas solo junto con `schema.md` (ADR-0011) |
| `internal/evidence/` | `trustfold verify`: Scorecard (binario comprobado por hash) + API de GitHub → bloque `verification` (ADR-0013). **No escribe el catálogo** | Requiere aprobación (`ask`); tests en verde; cambiar la regla o la tabla de riesgos sube `MappingVersion` (D-015) |
| `scripts/` (`hooks/`, `git-hooks/`, `sandbox/`) | Hook de Claude Code, `pre-commit` de git y harness del sandbox, todos versionados | Requiere aprobación (`ask`); endurecer es Nivel B y relajar es Nivel A |
| `.claude-plugin/`, `plugin/` | Plugin de Claude Code (la raíz del repo es el plugin): skill `trustfold` y `plugin/trustfold.sh`, que descarga el binario del release y lo comprueba contra `plugin/checksums.txt` (ADR-0027) | Cambiar versión y hashes juntos, en un PR |
| `spikes/` | Trials desechables (referencia, no producción) | No usar como dependencia |
| `bin/` | Binario compilado (ignorado por git) | `go build -trimpath -ldflags="-s -w" -o bin/trustfold ./cmd/trustfold` |
| `.claude/settings.json` | Permisos y hooks | Editar solo con confirmación |
| `.claude/commands/` | `/add-tool`, `/verify`, `/session-end` | Editar con confirmación |
| `.claude/agents/` | `verifier` (solo lectura), `curator` (solo lectura) | Editar con confirmación |
| `.claude/skills/verification-procedure/` | Procedimiento de evidencia | Editar con confirmación |

## Contratos de datos

- Catálogo: [`docs/schema.md`](docs/schema.md) v0.3.0. Tipo U1 (URL verificable) y reglas cruzadas R1–R7 obligatorias (R7: ninguna credencial reconocible en la entrada, ADR-0022). Validador: `internal/validator`, en coherencia con el documento mediante los tests de ADR-0011.
- **Setup por clon:** `go build -trimpath -ldflags="-s -w" -o bin/trustfold ./cmd/trustfold` y `git config core.hooksPath scripts/git-hooks`. Para `verify`: Scorecard v5.7.0 (en el PATH o con `TRUSTFOLD_SCORECARD`) y `GITHUB_AUTH_TOKEN="$(gh auth token)"`.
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
| [0008](docs/decisions/0008-motores-de-evidencia.md) | Scorecard (CLI) + API de GitHub en Fase 1; especialista MCP en Fase 2; motores fuera del pre-commit; API solo vía `api.scorecard.dev` | Aceptada (candidato MCP superado por 0019) |
| [0009](docs/decisions/0009-niveles-de-decision.md) | Niveles de decisión A/B/C, delegación y protocolo de gobernanza | Aceptada (por delegación del director) |
| [0010](docs/decisions/0010-urls-verificables.md) | Tipo U1 "URL verificable" en `schema.md` 0.2.0; el hook la cita sin "etc." | Aceptada (por delegación del director) |
| [0011](docs/decisions/0011-coherencia-schema-validador.md) | JSON Schema a mano + tests de coherencia anclados en `schema.md` (supera parcialmente a 0006) | Aceptada (por delegación del director) |
| [0012](docs/decisions/0012-escritura-en-catalogo.md) | Sin `deny` en `catalog/`; el hook determinista bloquea Edit/MultiEdit y valida Write; el `pre-commit` es la segunda capa | Aceptada (por delegación del director) |
| [0013](docs/decisions/0013-mapeo-scorecard.md) | Mapeo de Scorecard: hallazgos ponderados por riesgo (Critical/High < 10, Medium/Low < 5) y texto original de Scorecard; versión de mapeo en `engines` | Aceptada (por delegación del director) |
| [0014](docs/decisions/0014-cierre-fase-1-sin-veredicto.md) | Fase 1 se cierra con entradas con evidencia; el primer veredicto humano es criterio diferido (Fase 2), con canal por uso real del director; `CLAUDE.md` intacto | Aceptada (por delegación del director) |
| [0015](docs/decisions/0015-evidencia-subcampos-opcionales.md) | Evidencia con tablas y obligatoriedad explícita ("omitido = no evaluado"); versionado SemVer del contrato por conjunto de entradas válidas | Aceptada (por delegación del director) |
| [0016](docs/decisions/0016-comando-de-build.md) | Un solo comando de build: `go build -trimpath -ldflags="-s -w"` (margen de rendimiento ≈ 26 ms) | Aceptada (por delegación del director) |
| [0017](docs/decisions/0017-alcance-fase-2.md) | Alcance de Fase 2: CI → especialista MCP → sandbox, con criterios medibles por pieza | Aceptada con correcciones (por delegación del director); orden superado en parte por 0019 |
| [0018](docs/decisions/0018-repositorio-publico.md) | Repositorio público (historial escaneado antes); `main` protegida: PR + 3 checks de la CI, `enforce_admins`, sin force push | Aceptada (por delegación del director); macOS opcional por 0026 |
| [0019](docs/decisions/0019-especialista-mcp-tras-sandbox.md) | `mcp-trust` rechazado por mantenimiento; Fase 2 = CI → sandbox → especialista MCP (spike de alternativas) | Aceptada (por delegación del director); especialista movido a Fase 3 por 0023 |
| [0020](docs/decisions/0020-trazas-locales-aceptadas.md) | Trazas locales menores aceptadas sin reescribir historial; corrige un hecho de 0018 | Aceptada (por delegación del director) |
| [0021](docs/decisions/0021-diseno-del-sandbox.md) | Sandbox: VM desechable de GitHub Actions + contenedor endurecido sin red; canarios; registro en `trials/` | Aceptada con correcciones (por delegación del director) |
| [0022](docs/decisions/0022-r7-credenciales-en-texto-libre.md) | Regla R7 (sin credenciales reconocibles en la entrada); `schema.md` 0.3.0 | Aceptada (por delegación del director) |
| [0023](docs/decisions/0023-cierre-fase-2.md) | Fase 2 cerrada (criterio de ADR-0014 cumplido: `mcp-inspector` `partial`); especialista MCP a Fase 3 condicionado a candidato; criterio de entrada de Fase 3 | Aceptada (por delegación del director) |
| [0024](docs/decisions/0024-alcance-fase-3.md) | Alcance de Fase 3: pulido (puntos 1–9, `decided_by` verificable, resumen en inglés) y después hackathon (plugin + más entradas, con aprobación expresa); MCP server, overlay y sandbox con red en Fase 4 | Aceptada (decisiones del director); decisión 6 superada por 0026; criterio del punto 15 superado por 0028 |
| [0025](docs/decisions/0025-decided-by-verificable.md) | `decided_by` verificable: el job `verdict-author` de la CI exige que todo veredicto añadido, cambiado o retirado sea del autor del PR | Aceptada (decisión del director; diseño por delegación) |
| [0026](docs/decisions/0026-macos-informativo.md) | macOS de obligatorio a informativo en `main` (supera en parte a 0018 y 0024); `verdict-author` obligatorio | Aceptada (decisión del director) |
| [0027](docs/decisions/0027-plugin-y-binarios-en-releases.md) | Plugin de Claude Code (raíz del repo = marketplace + plugin) con binarios por SO en GitHub Releases, hash fijado en el plugin; sin Go en la máquina del usuario | Aceptada (decisión del director; diseño por delegación) |
| [0028](docs/decisions/0028-cierre-fase-3.md) | Fase 3 cerrada: 5 entradas, 3 veredictos humanos, plugin y binarios; el trial del sandbox solo se exige si el sandbox puede ejecutar la herramienta (supera en parte a 0024) | Aceptada (decisión del director) |

Un ADR en estado "Propuesta" no es vinculante hasta que el director lo apruebe y pase a "Aceptada". Los ADRs nuevos se añaden a esta tabla.

## Workflow

1. **Al empezar:** leer `progress.md` (el hook SessionStart lo inyecta) y trabajar sobre "Siguiente".
2. **Durante:** las decisiones nuevas se clasifican con `docs/governance.md`. Nivel A → ADR. Nivel B → entrada en `derivations.md` antes de actuar. Cambios de schema: ADR + `schema_version` + fixtures.
3. **Al terminar:** `/session-end`. Actualiza `progress.md` como tablero, con una sola entrada de bitácora.
4. **Commits:** solo con aprobación explícita del director y con los hooks de validación pasando. Nunca `--no-verify`.
5. **Fase actual: Fase 3 cerrada ([ADR-0028](docs/decisions/0028-cierre-fase-3.md)).** Fases 1, 2 y 3 cerradas (ADR-0014, ADR-0023, ADR-0028). La Fase 4 (servidor MCP, overlay personal, captura desde vídeo, sandbox con red) no empieza sin un ADR de alcance aprobado por el director. El siguiente entregable lo marca "Próximo paso" en `progress.md`.

## Prohibiciones duras

- **Nunca inventar URLs**, autores, fechas, scores ni SHAs. Lo no observado es `null`.
- **Nunca poner un veredicto positivo** (`fulfilled`/`partial`) sin `verification.status: completed`, ni poner veredicto alguno en nombre de una persona.
- **Nunca `git push --force`** (ni `-f` ni `--force-with-lease`), ni `git reset --hard`, ni saltarse hooks.
- Nunca escribir en `catalog/` con Bash (redirecciones, `sed -i`, scripts): solo con Write, para que el hook valide.
- Nunca ejecutar, clonar para ejecutar o instalar el código de una herramienta evaluada fuera de un sandbox.
- Nunca commitear ni pushear sin aprobación explícita.
