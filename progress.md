# Progreso: TrustFold

> Tablero vivo. Se actualiza al final de cada sesión con `/session-end`. La bitácora va al final y es breve.

## Milestone actual

**Fase 1: Validador, CLI y primeras entradas. ALCANCE CERRADO (2026-12-06; [D-008](docs/decisions/derivations.md), reinterpretado por [ADR-0014](docs/decisions/0014-cierre-fase-1-sin-veredicto.md)).** **CLI de solo lectura en `main`** (`list`, `show`, `search`, `--json`; D-039): era el último entregable.
**Fase 2: CERRADA (2026-12-07, [ADR-0023](docs/decisions/0023-cierre-fase-2.md)).** CI (D-044, `main` protegida, ADR-0018) y sandbox ([ADR-0021](docs/decisions/0021-diseno-del-sandbox.md), `trials/`) hechos. Criterio de salida de ADR-0014 cumplido: **`mcp-inspector` = `partial`** (IanBertoni, PR #11), apoyado en 2 ejecuciones reproducibles del sandbox (runs 47847406167 y 47847648467). El especialista MCP pasa a la **Fase 3**, condicionado a un candidato viable (deuda 24).
**Fase 3: CERRADA (2026-12-08, [ADR-0028](docs/decisions/0028-cierre-fase-3.md)).** Primera mitad (pulido, PR #14 a #16) y segunda mitad (plugin de Claude Code con binarios en Releases, ADR-0027, PR #18 y #19; entradas y veredictos, PR #18 y #20). Catálogo: 5 entradas con evidencia, 3 con veredicto humano (`mcp-inspector` `partial` con trial reproducible; `playwright-mcp` y `context7` `partial` por uso del director). ADR-0028 supera en parte el criterio del punto 15: el trial solo se exige si el sandbox puede ejecutar la herramienta. Fase 4: servidor MCP, overlay personal, captura desde vídeo, sandbox con red; necesita su ADR de alcance.
**Trial de Go + JSON Schema: aprobado y mergeado a `main`** (D-018, por delegación; [RESULTS.md](spikes/go-jsonschema/RESULTS.md)). **Validador de producción: en `main`** (`internal/validator`, `cmd/trustfold`; ADR-0011, D-020–D-023). **D-022 resuelto** con ADR-0012: `/add-tool` puede escribir; el hook determinista valida. **Trial de Scorecard: mergeado** (D-030). **`trustfold verify` en `main`** (ADR-0013, D-031, D-032): Scorecard v5.7.0 comprobado por hash + API de GitHub; probado en vivo sobre `yaml/go-yaml`. **Catálogo: 2 entradas reales** (`mcp-inspector`, `github-mcp-server`, D-035), con evidencia `completed` y veredicto `untested`. **Primer veredicto humano: criterio de salida de Fase 2** (ADR-0014), con canal por uso real disponible para el director.
Contrato: `schema.md` **0.3.0**: tipo U1 "URL verificable" (ADR-0010), tablas de evidencia con "omitido = no evaluado" (ADR-0015) y regla **R7**, sin credenciales reconocibles en la entrada (ADR-0022).
Gobernanza: ADR-0009 (niveles A/B/C) + `docs/governance.md` + registro `docs/decisions/derivations.md` (D-001 a D-069).
Repositorio: https://github.com/IanBertoni/TrustFold

## Hecho

- `CLAUDE.md`: misión, principios, no-goals, mapa, contratos, workflow y prohibiciones.
- `.claude/settings.json`: permisos (allow/ask/deny) y hooks:
  - `SessionStart` inyecta este archivo.
  - `PreToolUse` en `Write|Edit|MultiEdit`: hook determinista (`trustfold hook claude`) que valida cada Write completo en `catalog/` y bloquea Edit y MultiEdit, sin reglas `deny` (ADR-0012, D-023, D-025). Sustituye al hook provisional basado en prompt y al `deny` de Edit de la Fase 0.
  - Reglas `ask` sobre las zonas protegidas; las reglas `Edit` cubren también Write (D-057).
  - git en allow solo con comandos exactos (`git status`, `git diff`, `git diff --stat`, `git log --oneline`), tras una revisión de seguridad que detectó que `git diff*` permitía `--output`, `--ext-diff` y `--no-index`.
- Comandos `/add-tool` (alta y re-verificación, D-061), `/verify`, `/verdict` (D-060), `/session-end`; subagentes `verifier` y `curator` (solo lectura); skill `verification-procedure`.
- `docs/`: `architecture.md`, `schema.md` (v0.1.0 → v0.2.0, ADR-0010 → **v0.3.0**, ADR-0022), `verification.md`, `trials.md`, `glossary.md`, ADRs 0001–0024.
- **Trial de Go + JSON Schema** (`spikes/go-jsonschema/`, referencia y no producción): mergeado en `5b9229f`. Con schema 0.2.0: catálogo real 59,8 ms, 500 sintéticas 199,3 ms; suite 251/251; 4 fixtures válidos + 18 inválidos + ejemplo. Primera ejecución de un binario nuevo: 662–727 ms (Defender, una vez por instalación).
- Hook de `catalog/` alineado con el contrato: cita U1 literalmente, sin "etc." (ADR-0010).
- **Validador de producción (2026-12-06):** `trustfold validate [dir]` y `trustfold hook claude`; JSON Schema a mano con tests de coherencia anclados en `schema.md` (ADR-0011, verificados por mutación); unicidad de `id` en todo el catálogo; 22 fixtures + 2 catálogos de directorio. Rendimiento: catálogo real **48,0 ms**, 500 sintéticas **186,9 ms**. Hook de Claude Code de comando (determinista) y `pre-commit` de git versionado (valida el índice y avisa si falta `progress.md`).
- `README.md` en inglés con las palabras clave de descubrimiento.
- `LICENSE`: texto canónico de la ASF (`https://www.apache.org/licenses/LICENSE-2.0.txt`), sin editar. 11 358 bytes, SHA-256 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`.
- Repositorio renombrado a `IanBertoni/TrustFold`; About (ADR-0005) y topics `mcp`, `claude-code`, `ai-agents`, `tool-registry`, `supply-chain-security`, `developer-tools` aplicados con `gh`.
- `.gitignore` para secretos (`.env`, `.env.*`, `*.pem`, `*.key`) y `settings.local.json`.
- **Verificación empírica de los deny de secretos (2026-12-06):** con un `.env.test` inocuo, la regla `Read(.env.*)` bloqueó Write, Grep con ruta explícita (`Permission to read ... has been denied`), y la Bash que lo nombraba. Grep y Glob sobre todo el repo no lo devolvieron, mientras que un control sobre `.claude/` sí encontraba archivos. **No se necesitan reglas extra para Grep/Glob.** Matiz: la existencia del archivo no se pudo comprobar de forma independiente, porque la Bash también estaba bloqueada; lo creó el director con `!`.
- ADRs 0006 (Go), 0007 (CC-BY-4.0 para datos, `LICENSE-DATA` canónico de creativecommons.org, SHA-256 `9ba9550ad48438d0836ddab3da480b3b69ffa0aac7b7878b5a0039e7ab429411`) y 0008 (Scorecard) **aceptados** por el director el 2026-12-06, con condiciones integradas en los ADRs.
- Hostname de la API de Scorecard confirmado: `api.scorecard.dev` (ADR-0008).
- README actualizado con las decisiones aceptadas (licencia dual, Go, Scorecard).
- Herramienta local: `gh` 2.106.1, autenticado con la cuenta del mantenedor.
- **Primer veredicto humano (2026-12-07):** `mcp-inspector` → `partial`, dictado por el director y transcrito literalmente con `decided_by: IanBertoni`. Se apoya en los registros del sandbox (runs 47847406167 y 47847648467). Se escribió con Write de la entrada completa y la validó el hook. Solo cambia el bloque `verdict`.

## Deuda técnica

1. ~~Validación de schema no determinista~~ **Cerrada** (D-023): hook de comando con el binario.
2. ~~`progress.md` no forzable~~ **Mitigada** (D-023): el `pre-commit` avisa sin bloquear, como se decidió en el dry-run.
3. ~~Bash puede escribir en `catalog/`~~ **Cerrada** (D-023 + D-044): el `pre-commit` valida el índice y la CI valida el catálogo en cada PR y push a `main`, tenga o no el clon `core.hooksPath`. Sin protección de rama, un push directo a `main` se detecta después, no se impide (deuda 23).
4. **Patrones de secretos fuera de las reglas deny:** `*.pem`, `*.key` y `secrets.*` están en `.gitignore` pero no tienen reglas `Read` deny. Añadirlas si aparecen en el repo.
5. **`gh` y `go` fuera del PATH de la sesión del agente** hasta reiniciar la terminal (se usó la ruta completa).
6. ~~Rendimiento solo medido en Windows~~ **Cerrada** (D-044): la CI mide en cada ejecución (calentamiento + mediana de 10, falla a ≥ 100 ms). Primera ejecución (run 47762499107): ubuntu 12,7–13,6 ms, windows 12,2–13,4 ms, macOS 17,7–26,3 ms. La máquina local da ≈ 75 ms: el coste es del arranque del proceso en esa máquina (deuda 7), no del programa.
7. **Primera ejecución de un binario nuevo ≈ 0,7 s** (análisis de Defender). Aceptado: ocurre una vez por instalación (D-018).
8. ~~D-022~~ **Resuelta** (ADR-0012, D-025): sin `deny`; el hook bloquea Edit/MultiEdit y valida Write.
9. ~~Hook sin probar en vivo~~ **Cerrada** (D-034): en vivo, `<owner>` bloqueado por el binario, Write válido aceptado y Edit bloqueado.
10. ~~README desactualizado~~ **Resuelta** (D-026).
11. ~~`setup` manual por clon sin `CONTRIBUTING.md`~~ **Cerrada** (D-038): documentado en `CONTRIBUTING.md` §1. El setup sigue siendo manual hasta la CI de Fase 2.
12. ~~Secretos en campos de texto libre~~ **Cerrada para el catálogo** (ADR-0022, D-051): la regla R7 del validador rechaza credenciales con formato reconocible en cualquier campo, en el hook, el `pre-commit` y la CI, sin repetir el valor. Límite conocido: un secreto sin formato reconocible pasa. Fuera del catálogo, la defensa es la auditoría con gitleaks (D-048).
13. ~~Bash puede recompilar `bin/trustfold` con un validador debilitado~~ **Cerrada** (D-044 + ADR-0018): la CI compila desde el código fuente y `main` exige sus 3 checks, también para administradores. Un validador debilitado en local ya no llega a `main`.
14. **Rate limit de GitHub para `verify`:** mitigado con una consulta previa de `/rate_limit` (mínimo 150; D-032). **Sin caché ni lotes** (deuda): unas 60 verificaciones por hora y token; la re-verificación del catálogo (D-015) va en ventanas de una hora.
15. ~~Instalación de Scorecard sin documentar~~ **Cerrada** (D-038): `CONTRIBUTING.md` §1 explica la descarga con checksum. El binario de 85 MB sigue siendo requisito de `verify` (comprobado por SHA-256, D-031).
16. **`has_tests` y `osi_approved` se omiten** en la evidencia (desconocido no es `false`, D-031). Valorar una lista OSI verificada y una heurística de tests documentada.
17. ~~README desactualizado tras `verify`~~ **Resuelta** (D-033).
18. ~~`/add-tool` sin probar de extremo a extremo~~ **Cerrada** (D-035): dos entradas reales por el flujo completo (`verify` → `verifier` → `curator` → Write + hook → `validate` → `pre-commit`).
19. ~~`schema.md` no dice si `osi_approved`/`has_tests` son opcionales~~ **Cerrada** (ADR-0015, D-037): tablas con obligatoriedad explícita y tests de coherencia que las cubren.
20. ~~Veredicto humano pendiente~~ **Cerrada** (2026-12-07; registrada en ADR-0023 como criterio de salida cumplido): `mcp-inspector` = `partial`, decidido por el director sobre el trial reproducible del sandbox. Cubre solo el cliente CLI; la interfaz web y la de terminal siguen sin evaluar.
21. ~~Revisión automática de seguridad de `f3ad4e6` sin veredicto~~ **Cerrada** (D-040, 2026-12-07): `/security-review` sobre el rango `aa81b5a..f3ad4e6`, sin hallazgos (solo un test en Go y Markdown; el JSON Schema embebido no cambió). La revisión automática de `29d5338` (CLI) también se completó: sin hallazgos.
22. ~~Rendimiento de la CLI sin margen con el build documentado~~ **Cerrada** (ADR-0016, D-041): build único `go build -trimpath -ldflags="-s -w"`; mediana 71–74 ms en `validate`/`list`/`show`/`search` (≈ 26 ms de margen).
23. ~~Protección de rama no disponible~~ **Cerrada** (ADR-0018, D-045): historial escaneado sin hallazgos, repositorio público (`gh repo edit --visibility public`) y `main` protegida con `gh api` (PR + 3 checks `test (*)` con la rama al día, `enforce_admins`, sin force push ni borrado). Los runners estándar no consumen minutos en un repositorio público.
24. **Sin análisis específico de MCP: fuera del alcance de la Fase 3** (ADR-0024; antes ADR-0023, ADR-0008, D-035). Se reconsidera si aparece un candidato viable. `mcp-trust` rechazado (D-046, ADR-0019). **Sin candidato.** Pasa detrás del sandbox: spike de alternativas, comprobando el mantenimiento antes de instalar nada y probando dentro del sandbox lo que no tenga binario con checksum. Mitigación: la advertencia del `verifier` para `kind: mcp-server`.
25. ~~Trazas locales en el historial público y en un ADR aceptado~~ **Cerrada** (ADR-0020, D-049): se aceptan sin reescribir historial; ADR-0020 corrige la afirmación falsa de ADR-0018 sobre `MARKIN~1`, y ADR-0018 solo cambia su línea de estado.
26. ~~Etapa 1 del sandbox sin test en la CI~~ **Cerrada** (D-053, por delegación): la etapa 1 vive en `scripts/sandbox/stage1-npm.sh`, que llaman `trial.yml` y `sandbox-canaries`. La CI ejecuta `npm ci` dentro del contenedor sobre un fixture sin dependencias, y comprueba que el `.npmrc` se borra y que se rechaza el shrinkwrap. Mutación: reintroducir el fallo de D-052 hace fallar ese paso. Límite: la descarga real de paquetes solo la ejercita `trial.yml`.
27. ~~Runners de macOS sin asignar en `main`~~ **Cerrada** (ADR-0026, 2026-12-08): macOS deja de ser obligatorio y sigue corriendo como informativo. Historial (2026-12-07): el job `test (macos-latest)` se canceló sin ningún paso tras 15 min en cola en af0a9aa (verde al relanzarlo) y dos veces en 871b3be (run 47849547432, no relanzado por instrucción del director). Es infraestructura de GitHub: el mismo contenido pasó macOS en los PR #8 y #9. También ocurrió en el run de la mutación del PR #10 (47858579105), en fbd8691 (run 47865089513) y en el PR #11, donde pasó al relanzarlo una vez. En 0dc1b1a (run 47878987732), macOS se canceló sin pasos. En el PR #12 pasó al relanzarlo una vez. En def7d65 (run 47884291498), ubuntu, windows y canarios están en verde y macOS seguía en cola sin runner al proponer el PR siguiente. **Mitigada** (D-062): `rerun-macos.yml` relanza automáticamente, hasta 2 veces, el job de macOS cancelado sin pasos, y los jobs tienen `timeout-minutes: 20`. El check sigue siendo obligatorio (ADR-0024).
28. **`license.spdx_id: NOASSERTION` ambiguo** (2026-12-08, `verifier`): `internal/evidence/github.go` escribe `NOASSERTION` tanto si GitHub detecta un archivo de licencia sin identificar (`mcp-reference-servers`) como si no detecta ninguno (`license: null`, caso de `anthropics/claude-code`). Corregirlo toca `internal/evidence` (aprobación) y quizá el schema.
29. ~~Binarios de `v0.1.0-alpha` con `vcs.modified=true`~~ **Cerrada** (2026-12-08): `release.yml` compilaba dentro del checkout y `dist/` contaba como cambio. El workflow compila ahora en `$RUNNER_TEMP`. `v0.1.0-alpha` se rehízo desde `main` (`1702752`): `vcs.revision=1702752…`, `vcs.modified=false`.

## Excepciones registradas

- **`cmd/trustfold/read_test.go:70` modificado sin aprobación previa** (PR #11, `1ec65ca`, 2026-12-07). `CLAUDE.md` exige aprobación (`ask`) para `cmd/trustfold/`. Cambio: `d["status"] != "untested"` → `d["status"] == nil`. **Justificación:** el test (D-039) quiere comprobar que `show --json` devuelve la entrada completa; exigir `untested` era una foto de los datos del catálogo real cuando se escribió (las 2 entradas estaban en `untested`), no parte del contrato de la CLI. El primer veredicto humano lo rompió en los 3 SO. No hay alternativa sin tocar el archivo, porque el test lee el catálogo real; la condición nueva es el cambio mínimo y sigue fallando si falta `verdict`. Los veredictos no los protege este test sino R1/R2, el hook y el proceso. **Revisado por el agente a petición del director (2026-12-07): correcto, se mantiene. Revisión del director completada: aprobada (2026-12-07).** Motivos del director: el test describía los datos del catálogo, no el comportamiento; el cambio es el mínimo posible; la protección de los veredictos la dan R1/R2, el hook y el proceso, no este test.

## Lecciones

- **La gobernanza funcionó con un veredicto** (2026-12-08, `context7`): las primeras `notes` dictadas por el director decían que la evidencia no mostraba problemas críticos ni permisos excesivos, y la entrada registraba 33 vulnerabilidades, Token-Permissions y Signed-Releases de riesgo alto. El agente no las reescribió ni las transcribió sin avisar: señaló la contradicción y ofreció opciones. El director dictó notas nuevas. Evidencia ≠ veredicto (ADR-0003) protege también del error humano: el veredicto es del director, pero no puede contradecir sin aviso los datos que tiene al lado.
- **Limpieza con rutas literales o guardas explícitas** (2026-12-07): los comandos de limpieza deben usar rutas literales o guardas explícitas; `$TMP` en Windows apunta a toda la carpeta temporal del usuario. Nunca `rm -rf "$TMP"`: usar directorios propios dentro del scratchpad.

## Alcance de Fase 1: CERRADO (D-008, ADR-0014, ADR-0015)

**Objetivo:** que una herramienta real entre al catálogo de punta a punta con validación determinista.

### Criterios de éxito de las condiciones de aprobación

| # | Condición | Criterio medible | Estado |
|---|---|---|---|
| 1 | **Trial Go + JSON Schema (bloqueante, ≤ 1 día)**, ADR-0006 + D-008 | JSON Schema: `santhosh-tekuri/jsonschema/v6` (reserva `google/jsonschema-go`). YAML: `go.yaml.in/yaml/v4` (D-012; reserva v3). **Rendimiento, las dos bloquean:** (a1) catálogo real < 100 ms; (a2) 500 entradas sintéticas < 300 ms. Mediana de 10 ejecuciones, binario incluido. **Capability:** casos de `$ref`, `oneOf`, `anyOf`, `patternProperties` del JSON-Schema-Test-Suite 2020-12. **Integración:** schema real de `schema.md` (R1–R6, enums, `additionalProperties`, `format` en modo aserción), anclas y alias rechazados. Si cualquiera falla: parar, y el fallback va en un ADR de supersesión. | **PASA**: 55,1 ms / 190,2 ms; suite 251/251; integración 19/19 fixtures + ejemplo. **Mergeado** (D-018) |
| 2 | **Hostname de la API de Scorecard**, ADR-0008 | Confirmado y versionado en ADR-0008: `api.scorecard.dev` (ambos responden HTTP 200; el README oficial solo cita este). | **Hecho** (2026-12-06) |
| 3 | **README actualizado antes del commit de cierre** | README refleja ADRs 0006–0008 sin prometer nada fuera de ellos. | **Hecho** (en este commit) |

### Entregables (en orden)

0. ~~**Trial**~~ **Hecho y mergeado** (D-018).
1. ~~Validador de producción~~ **Hecho** (ADR-0011, D-020–D-023), salvo la prueba en vivo del hook (deuda 9).
   - D-022 resuelto (ADR-0012).
2. ~~Integración `verify`~~ **Hecho** (ADR-0013, D-030–D-032): `bin/trustfold verify <id|url>` imprime el bloque, no escribe; degradación a `failed` o sin bloque; consulta previa del rate limit.
3. ~~CLI de solo lectura~~ **Hecho** (D-039): `validate`, `list`, `show`, `search`, con `--json`.
4. ~~Tres entradas reales con veredicto humano en una~~ **Cerrado, reinterpretado por ADR-0014:** 2 entradas con evidencia `completed` (D-035) + canal de veredicto documentado. "≥ 1 veredicto humano" pasa a criterio de salida de Fase 2.
5. ~~`CONTRIBUTING.md`~~ **Hecho** (D-038).
6. **Fuera de alcance:** servidor MCP, especialista MCP (`mcp-trust`, Fase 2), publicación en npm/PyPI, CI (Fase 2).

## Próximo paso

**Fase 3, primera mitad (ADR-0024).** Un PR por punto, con la CI en verde.

| # | Punto | Estado |
|---|---|---|
| 1 | README alineado con el estado real | **hecho** (PR del punto 1) |
| 2 | Escritura protegida (Edit y Write) en `cmd/trustfold/`, `internal/validator/`, `internal/evidence/`, `scripts/` | **hecho** (`phase3-batch-1`, D-057: `Edit` ya cubre Write; `scripts/**` completo) |
| 3 | Veredicto visible en `list` y `search` | **hecho** (`phase3-batch-1`, D-058) |
| 4 | Consulta desde cualquier directorio | **hecho** (`phase3-batch-1`, D-059: `TRUSTFOLD_CATALOG`) |
| 5 | Comando `/verdict` | **hecho** (`phase3-batch-1`, D-060; sin probar de extremo a extremo: necesita un veredicto real) |
| 6 | `/add-tool` actualiza entradas existentes | **hecho** (`phase3-batch-1`, D-061; modo actualización sin probar de extremo a extremo) |
| 7 | macOS en la CI: reintento automático y timeout | **hecho** (`phase3-batch-1`, D-062; se activa al llegar a `main`) |
| 8 | Docs desfasadas (`progress.md` "Hecho", `verification.md`, `CONTRIBUTING.md`) | **hecho** (`phase3-batch-1`, D-063) |
| 9 | Prueba real del trial tras el PR #10 | **hecho** (`phase3-batch-1`, D-064: run 47895530253 reproduce las dos anteriores) |
| — | `decided_by` verificable (ADR propio) | **hecho** (`phase3-batch-1`, ADR-0025, D-065) |
| — | Resumen en inglés (`docs/decisions/summary-en.md`) | **hecho** (`phase3-batch-1`, D-066) |

**Fase 3, segunda mitad (ADR-0024, aprobada por el director el 2026-12-08).**

| # | Punto | Estado |
|---|---|---|
| 13 | Plugin de Claude Code | **hecho** (PR #18 y #19, ADR-0027; release `v0.1.0-alpha` desde `main`). Criterio cumplido: el director lo instaló con `claude plugin marketplace add IanBertoni/TrustFold` + `install trustfold@trustfold`, y desde otro proyecto el agente obtuvo la evidencia y el veredicto de una entrada |
| 15 | Más entradas | **hecho** (PR #18 y #20, D-069; criterio de ADR-0028): `playwright-mcp` y `context7` con veredicto `partial` del director (PR #20, `verdict-author` en verde con autor = `decided_by`); `mcp-reference-servers` `untested`; `claude-code` rechazada por el `curator`. **Criterio de ADR-0024 no cumplido a la letra:** ninguna entrada nueva tiene prueba reproducible del sandbox. El director considera que no es un defecto (evidencia automática + veredicto humano; `mcp-inspector` cubre la reproducibilidad). |

**Cierre de Fase 3: hecho** ([ADR-0028](docs/decisions/0028-cierre-fase-3.md)): los tres criterios comprobados; el del punto 15, con el criterio reinterpretado por el director. Guion de la demo de 3 minutos en [`docs/demo.md`](docs/demo.md).

## Decisiones tomadas

| Decisión | ADR |
|---|---|
| Misión y no-goals | [0001](docs/decisions/0001-mision.md) |
| Licencia Apache-2.0 | [0002](docs/decisions/0002-licencia.md) |
| Evidencia automática separada del veredicto humano | [0003](docs/decisions/0003-modelo-de-verificacion.md) |
| MVP = catálogo + CLI + plugin de Claude Code; MCP después | [0004](docs/decisions/0004-mvp-capa-de-exposicion.md) |
| Nombre TrustFold; About y topics | [0005](docs/decisions/0005-renombre-trustfold.md) |
| Catálogo en YAML, un archivo por entrada | [schema.md](docs/schema.md) |
| Docs internos en español; README y About en inglés | — |
| Validador y CLI en Go; JSON Schema como artefacto canónico; spike bloqueante | [0006](docs/decisions/0006-lenguaje-de-implementacion.md) |
| Datos de `catalog/` bajo CC-BY-4.0 (`LICENSE-DATA`); supera en parte a 0002 | [0007](docs/decisions/0007-licencia-de-datos.md) |
| Scorecard (CLI) + API de GitHub en Fase 1; especialista MCP en Fase 2; motores fuera del pre-commit; API vía `api.scorecard.dev` | [0008](docs/decisions/0008-motores-de-evidencia.md) |
| Niveles de decisión A/B/C, delegación y protocolo de gobernanza (E1, E6) | [0009](docs/decisions/0009-niveles-de-decision.md) |
| Alcance de Fase 1 aprobado con cambios (por delegación) | [D-008](docs/decisions/derivations.md) |
| Política de dependencias (E2), fixtures obligatorios (E4) como principios 7 y 8 de CLAUDE.md | [D-010, D-013](docs/decisions/derivations.md) |
| YAML: `go.yaml.in/yaml/v4` (Nivel B) | [D-012](docs/decisions/derivations.md) |
| Estructura de tests del validador (Nivel B) | [D-014](docs/decisions/derivations.md) |
| Re-verificación al cambiar la versión de un motor (E5 modificada) | [D-015](docs/decisions/derivations.md) |
| R4 y R5 en código Go (JSON Schema no expresa R4) | [D-017](docs/decisions/derivations.md) |
| Merge del trial aprobado (por delegación) | [D-018](docs/decisions/derivations.md) |
| Tipo U1 "URL verificable"; `schema.md` 0.2.0 (por delegación) | [0010](docs/decisions/0010-urls-verificables.md), [D-019](docs/decisions/derivations.md) |
| JSON Schema a mano + tests de coherencia anclados; supera parcialmente a 0006 (por delegación) | [0011](docs/decisions/0011-coherencia-schema-validador.md), [D-020](docs/decisions/derivations.md) |
| Paquete `internal/validator` (Nivel C); hooks deterministas (Nivel B) | [D-021, D-023](docs/decisions/derivations.md) |
| Correcciones de seguridad del hook y de U1 (Nivel B) | [D-024](docs/decisions/derivations.md) |
| Escritura en `catalog/`: sin `deny`, hook determinista + `pre-commit` (por delegación) | [0012](docs/decisions/0012-escritura-en-catalogo.md), [D-025](docs/decisions/derivations.md) |
| README actualizado al estado real (por delegación) | [D-026](docs/decisions/derivations.md) |
| Alias de rutas de Windows y rutas no absolutas en el hook (seguridad, Nivel B) | [D-027, D-028](docs/decisions/derivations.md) |
| Trial de Scorecard: viable; mapeo determinista propuesto | [D-029](docs/decisions/derivations.md) |
| Merge del trial de Scorecard (por delegación) | [D-030](docs/decisions/derivations.md) |
| Umbral ponderado por riesgo y texto original de Scorecard (por delegación) | [0013](docs/decisions/0013-mapeo-scorecard.md) |
| `verify` no escribe; binario por hash; rate limit previo (Nivel B) | [D-031, D-032](docs/decisions/derivations.md) |
| **Aceptada** (por delegación): Fase 1 se cierra con 2 entradas con evidencia; primer veredicto humano diferido a Fase 2, con canal por uso real | [0014](docs/decisions/0014-cierre-fase-1-sin-veredicto.md), [D-036](docs/decisions/derivations.md) |
| **Aceptada** (por delegación): tablas de evidencia con obligatoriedad explícita, "omitido = no evaluado"; SemVer por conjunto de entradas válidas | [0015](docs/decisions/0015-evidencia-subcampos-opcionales.md), [D-037](docs/decisions/derivations.md) |
| `CONTRIBUTING.md` (Nivel B) | [D-038](docs/decisions/derivations.md) |
| **Aceptada** (por delegación): comando de build único `go build -trimpath -ldflags="-s -w"` | [0016](docs/decisions/0016-comando-de-build.md), [D-041](docs/decisions/derivations.md) |
| **Aceptada con correcciones** (por delegación): alcance de Fase 2, CI → especialista MCP → sandbox | [0017](docs/decisions/0017-alcance-fase-2.md), [D-042, D-043](docs/decisions/derivations.md) |
| CI de Fase 2: workflow, acciones fijadas por SHA y `TestPerf` (Nivel B) | [D-044](docs/decisions/derivations.md) |
| Repositorio público y `main` protegida por la CI (por delegación) | [0018](docs/decisions/0018-repositorio-publico.md), [D-045](docs/decisions/derivations.md) |
| `mcp-trust` rechazado; Fase 2 = CI → sandbox → especialista MCP (por delegación) | [0019](docs/decisions/0019-especialista-mcp-tras-sandbox.md), [D-046, D-047](docs/decisions/derivations.md) |
| Trazas locales aceptadas sin reescribir historial (por delegación) | [0020](docs/decisions/0020-trazas-locales-aceptadas.md), [D-049](docs/decisions/derivations.md) |
| **Aceptada con correcciones:** diseño del sandbox | [0021](docs/decisions/0021-diseno-del-sandbox.md), [D-050](docs/decisions/derivations.md) |
| Etapa 1: `npm ci` sin cargar `/dev/null` dos veces (Nivel B) | [D-052](docs/decisions/derivations.md) |
| Etapa 1 compartida y probada en la CI; `CLAUDE.md` sincronizado con ADR-0021 (por delegación) | [D-053, D-054](docs/decisions/derivations.md) |
| Fase 2 cerrada; especialista MCP a Fase 3, condicionado (por delegación) | [0023](docs/decisions/0023-cierre-fase-2.md), [D-055](docs/decisions/derivations.md) |
| Alcance de Fase 3 (decisiones del director) | [0024](docs/decisions/0024-alcance-fase-3.md), [D-056](docs/decisions/derivations.md) |
| `decided_by` verificable: la CI exige que sea el autor del PR | [0025](docs/decisions/0025-decided-by-verificable.md), [D-065](docs/decisions/derivations.md) |
| macOS de obligatorio a informativo; `verdict-author` obligatorio (decisión del director) | [0026](docs/decisions/0026-macos-informativo.md) |
| Plugin de Claude Code con binarios en GitHub Releases (decisión del director) | [0027](docs/decisions/0027-plugin-y-binarios-en-releases.md) |
| Actions policy acotada para `verdict-author` (decisión del director) | [D-068](docs/decisions/derivations.md) |
| Cierre de Fase 3; trial del sandbox solo si el sandbox puede ejecutar la herramienta (decisión del director) | [0028](docs/decisions/0028-cierre-fase-3.md) |
| Regla R7 y `schema.md` 0.3.0 (por delegación) | [0022](docs/decisions/0022-r7-credenciales-en-texto-libre.md), [D-051](docs/decisions/derivations.md) |

## Preguntas abiertas

- **`forge verify`:** ningún proyecto encontrado coincide con la descripción del brief. ¿Tiene el director la URL exacta? (ADR-0008)
- **HarnessKit:** se confirmaron 18 reglas (no 20) y un score 0–100, pero no la fórmula; descartado como motor por opacidad (ADR-0008).
- ~~**`mcp-trust`**~~ **Resuelta** (D-046): licencia Apache-2.0; rechazado por falta de mantenimiento ([spike](spikes/mcp-trust/RESULTS.md)).
- ¿Disponibilidad del nombre TrustFold en npm/PyPI? No comprobada (menos relevante si se distribuye como binario Go).

## Bitácora

- **2026-12-06, Fase 0 (sesión 1).** Cimientos: CLAUDE.md, `.claude/`, docs, ADRs, tablero, README. Commit inicial `5fb2aae`.
- **2026-12-06, cierre de Fase 0.** LICENSE canónica, About y topics vía `gh`, permisos git endurecidos, deny de secretos verificado empíricamente, `.gitignore`. Siguiente: aprobación del alcance de Fase 1.
- **2026-12-06, decisiones pre-Fase 1.** Investigación web de motores; ADRs 0006 (Go), 0007 (CC-BY-4.0 para datos + `LICENSE-DATA` canónico) y 0008 (Scorecard) propuestos; sección "Decisiones vinculantes" en CLAUDE.md. Sin commit. Siguiente: aprobación del director.
- **2026-12-06, apertura de Fase 1.** Director aprueba ADRs 0006–0008 con condiciones; integradas en los ADRs y en "Próximo paso". Hostname de Scorecard confirmado. README actualizado. Siguiente: aprobación final del alcance y spike de Go.
- **2026-12-06, gobernanza.** Dry-run del protocolo (7 derivaciones). Por delegación del director: alcance de Fase 1 aprobado (D-008), E1–E6 resueltas (ADR-0009, `governance.md`, `dependencies.md`, `derivations.md`, principios 7 y 8, caducidad por motor). Go 1.27.4 instalado. Siguiente: trial en `trial/go-jsonschema`.
- **2026-12-06, trial.** Pasa las 4 medidas (rendimiento 55,1 / 190,2 ms; suite 251/251; integración completa). Hallazgos: R4 en código (D-017); discrepancia entre el hook y el contrato sobre URLs con marcadores (Nivel A, abierta). Siguiente: aprobación del merge por el director.
- **2026-12-06, cierre del trial.** Por delegación (solo esta sesión): merge aprobado (D-018, `5b9229f`) tras medir la primera ejecución de un binario nuevo; hallazgo 2 resuelto con ADR-0010 (U1, schema 0.2.0, ejemplo con datos reales, hook alineado, 3 fixtures). Siguiente: validador de producción.
- **2026-12-06, validador de producción.** Por delegación: ADR-0011 (tests anclados en lugar de generación; supera en parte a 0006). `cmd/trustfold` + `internal/validator`, unicidad de `id`, hook de comando, `pre-commit` versionado. Los 5 criterios se cumplen (48,0 / 186,9 ms; fixtures; unicidad; `<owner>` bloqueado; bypass por Bash bloqueado). Hallazgo D-022: el `deny` bloquea Write en `catalog/`. Siguiente: el director resuelve D-022 y luego Scorecard.
- **2026-12-06, seguridad + D-022 + README.** 5 hallazgos de seguridad corregidos (D-024), más un bypass propio por nombres 8.3 encontrado por los tests. Por delegación: ADR-0012 (sin `deny`; hook determinista sobre Write/Edit/MultiEdit; Write válido aceptado en vivo) y README al estado real (D-026). Hook en vivo pendiente para la siguiente sesión. Siguiente: trial de Scorecard.
- **2026-12-06, seguridad (D-027, D-028) + trial de Scorecard.** Dos diferenciales más de rutas de Windows cerrados en el hook (alias `catalog.`, streams `:` y `\?` con identidad de archivo; rutas no absolutas rechazadas). Trial de Scorecard v5.7.0 viable: tiempos, fixtures (3 repos × 2 ejecuciones), hostname `api.scorecard.dev`, mapeo determinista que valida con el validador de producción. Siguiente: aprobación del merge del trial y luego la integración de `verify`.
- **2026-12-06, integración de `verify`.** Por delegación: merge del trial de Scorecard (D-030), ADR-0013 (umbral ponderado por riesgo elegido con los datos reales; texto original en inglés). `internal/evidence` + `trustfold verify`: real sobre `yaml/go-yaml` en 40 s → `completed` y validado; timeout, binario falso, repo inexistente y host no GitHub degradan como está diseñado; un `failed` con veredicto `fulfilled` lo rechaza R1. Siguiente: prueba del hook en vivo (primera tarea) y 3 entradas reales.
- **2026-12-06, README + hook en vivo.** README al estado real tras `verify` (D-033, por delegación). Hook probado en vivo: `<owner>` bloqueado, válido aceptado, Edit bloqueado (D-034; deuda 9 cerrada). Siguiente: entradas reales.
- **2026-12-06, entradas reales.** `/add-tool` de extremo a extremo con evidencia real: `mcp-inspector` (7,8) y `github-mcp-server` (8,6), revisadas por `verifier` y `curator`, validadas por el hook en vivo y por el `pre-commit`. La entrada 3 (veredicto humano) queda para el director: `CLAUDE.md` prohíbe a un agente poner veredictos. README ajustado (el catálogo ya no está vacío).
- **2026-12-06, cierre de Fase 1 (tras la pausa).** Por delegación: ADR-0014 (Fase 1 se cierra con 2 entradas con evidencia; el primer veredicto humano pasa a criterio de salida de Fase 2, con un canal por uso real del director; `CLAUDE.md` intacto) y ADR-0015 (tablas de evidencia con "omitido = no evaluado", tests de coherencia extendidos y verificados por mutación, sin subir versión). `CONTRIBUTING.md` creado. Deudas 11, 15 (instalación documentada) y 19 cerradas; 20 reclasificada por ADR-0014. **Pendiente:** completar la tabla de deuda y el alcance en este archivo (quedó solo esta entrada porque la sesión se interrumpió). Siguiente: CLI de solo lectura (`list`, `show`, `search`).
- **2026-12-07, tablero completado.** Revisión automática de seguridad de `f3ad4e6`: no relanzable a mano (hook del plugin; HTTP 429 en la sesión anterior); revisión manual del diff sin hallazgos y deuda 21 abierta para confirmarla. Tabla de deuda (11, 15, 19 cerradas; 20 reclasificada), alcance de Fase 1 cerrado y filas de ADR-0014/0015 completadas. Siguiente: CLI de solo lectura.
- **2026-12-07, CLI de solo lectura.** `trustfold list`, `show <id>`, `search <query>` con `--json` (D-039): solo biblioteca estándar, validan el catálogo antes de mostrar, `show` imprime el YAML tal cual y busca el `id` entre las entradas cargadas. 6 tests con las 2 entradas reales, incluido uno de solo lectura (bytes y mtimes). Rendimiento: 95–99 ms con `go build` sin flags, 77–79 ms con el build del trial (deuda 22). README: Fase 1 completa. Siguiente: ADR de alcance de Fase 2.
- **2026-12-07, deudas 21 y 22 + alcance de Fase 2.** Por delegación: revisiones de seguridad completadas sin hallazgos (`29d5338` por el hook; `aa81b5a..f3ad4e6` con `/security-review`, D-040). ADR-0016: build con `-trimpath -ldflags="-s -w"` en `CLAUDE.md`, `CONTRIBUTING.md`, README y mensajes de los hooks; 71–74 ms de mediana. ADR-0017 redactado como **Propuesta** (CI → especialista MCP → sandbox, con criterios por pieza). Siguiente: aprobación de ADR-0017 por el director.
- **2026-12-07, Fase 2: alcance aceptado y CI.** Por delegación: revisión de `199a1f7` sin hallazgos; ADR-0017 aceptado con 4 criterios corregidos (D-043); `architecture.md` sincronizado. CI (PR #1, D-044): `checkout` y `setup-go` registrados antes y fijados por SHA; verde en los 3 SO; 19/19 fixtures inválidos rechazados; medianas de 12–26 ms. Deudas 3 y 6 cerradas, la 13 en su parte técnica; la 23 (protección de rama) se abre por el plan del repositorio. Siguiente: spike del especialista MCP.
- **2026-12-07, repositorio público + spike de `mcp-trust`.** CI de `main` tras el PR #2: verde en los 3 SO (run 47763167428). Por delegación: ADR-0018 (historial de 29 commits escaneado sin hallazgos; repositorio público; `main` protegida; deudas 13 y 23 cerradas). Spike de `mcp-trust` solo por API, sin instalar nada: licencia Apache-2.0, análisis estático por defecto (revisión de código) y **sin mantenimiento**, así que se rechaza; estabilidad y mapeo no evaluados. ADR-0019: el sandbox pasa delante del especialista MCP (deuda 24). Siguiente: ADR de diseño del sandbox.
- **2026-12-07, auditoría de sanitización.** CI del merge del PR #3 en verde en los 3 SO (run 47764637864). gitleaks v8.30.1 (binario oficial con SHA-256 comprobado, registrado antes en `dependencies.md`): `gitleaks git . --log-opts="--all"` → 26 commits con contenido (los 5 merges tienen el diff combinado vacío), **0 hallazgos**; `gitleaks dir .` → 0. PII: solo el usuario de GitHub, que es inherente al repo. Saneados en el contenido actual: `MARKIN~1` en `derivations.md`, la nota sobre el límite de uso y el detalle de la instalación de `gh` en `progress.md`. Sin reescribir historial. Residual en la deuda 25. Siguiente: ADR de diseño del sandbox y deuda 12.
- **2026-12-07, deuda 25, ADR del sandbox y R7.** CI de `main` en `13af612` en verde (run 47765803176). Por delegación: ADR-0020 (trazas aceptadas, se corrige un hecho de ADR-0018 sin reescribirlo; deuda 25 cerrada); ADR-0021 **Propuesta** (sandbox); ADR-0022 (regla R7 en el validador, `schema.md` 0.3.0, 2 entradas migradas con Write + hook, fixtures `r7-*` válido e inválido, tests por tipo de credencial y de coherencia, prueba de mutación detectada; deuda 12 cerrada para el catálogo). gitleaks sigue sin hallazgos. Siguiente: aprobación de ADR-0021.
- **2026-12-07, PR #7 + primer trial reproducible.** Clasificador de permisos operativo. PR #7 (rechazo de `npm-shrinkwrap.json`) mergeado (`311fda9`). Primera ejecución de `trial.yml` en `main` fallida en la etapa 1 antes de ejecutar nada (`double-loading config "/dev/null"`, regresión del PR #7). Corregida en el PR #8 (D-052), probada antes en la rama (run 47846748760) y mergeada (`af0a9aa`). `mcp-inspector` 2 veces en `main` ([47847406167](https://github.com/IanBertoni/TrustFold/actions/runs/47847406167), [47847648467](https://github.com/IanBertoni/TrustFold/actions/runs/47847648467)): misma `definition_sha256` y mismo harness, `cli-tools-list` y `cli-tools-call` con `exit_code` 0 y `sha256` idénticos (`build-cli` difiere, como se espera con `compare: false`). 10/10 canarios en ambas, `network: none`. Registros en `trials/mcp-inspector/` (`validate-trials`: 0 errores). Lección sobre `$TMP` registrada; deuda 26 abierta. Siguiente: primer veredicto humano del director.
- **2026-12-07, `CLAUDE.md` + deuda 26.** Por delegación: la fila de ADR-0021 en `CLAUDE.md` pasa a "Aceptada con correcciones" (D-054). Deuda 26 cerrada en esta sesión, porque cabía en una sesión corta (D-053): la etapa 1 está en un script compartido y la CI ejecuta `npm ci` en el contenedor; la mutación con el fallo de D-052 hace fallar el paso nuevo (run 47858579105). Deuda 27 (runners de macOS) documentada como excepción. Veredicto de `mcp-inspector` preparado para el director, sin decidir. Siguiente: el director dicta el veredicto.
- **2026-12-07, primer veredicto humano.** El director dicta `partial` para `mcp-inspector` con sus `notes`; transcritos literalmente (`decided_by: IanBertoni`, `decided_at: 2026-12-07`) con Write de la entrada completa, aceptado por el hook (`validate`: 2 archivos, 0 errores). `/add-tool` adaptado: la entrada ya existía, así que no se repitieron `verify`, `verifier` ni `curator`; solo cambia `verdict`. Deuda 20 cerrada. Siguiente: el director decide el cierre de Fase 2.
- **2026-12-07, cierre de Fase 2.** CI de `main` en 0dc1b1a: ubuntu, windows y canarios en verde; macOS en cola sin runner (deuda 27). Excepción de `TestShow` revisada y registrada: el cambio es correcto y mínimo. Por delegación: ADR-0023 (Fase 2 cerrada con el criterio de ADR-0014 cumplido; especialista MCP a Fase 3, condicionado a un candidato; criterio de entrada de Fase 3 definido; ADR-0017 y ADR-0019 solo cambian su línea de estado; `architecture.md` sincronizado). Siguiente: análisis de brecha para el director.
- **2026-12-07, pendientes del cierre de Fase 2.** El director aprueba la excepción de `TestShow` (`1ec65ca`). Por delegación: `CLAUDE.md` § Workflow, punto 5 → "Fase actual: 3 (pendiente de análisis de brecha y aprobación de alcance)". CI de `main` en def7d65: macOS en cola sin runner (deuda 27). Siguiente: análisis de brecha para el director.
- **2026-12-07, alcance de Fase 3.** El director decide el alcance tras el análisis de brecha (9 decisiones). ADR-0024 redactado; `CLAUDE.md` actualizado con la tabla de ADRs y la fase actual. Tabla de la primera mitad en "Próximo paso". Siguiente: punto 1 (README).
- **2026-12-07, Fase 3, primera mitad (pulido), en una rama.** ADR-0024 (alcance, PR #14) y punto 1 (README, PR #15) mergeados. Por orden del director, el resto va en `phase3-batch-1`, un commit por punto:
  - 2: escritura protegida, D-057 (`Edit` ya cubre Write según la documentación).
  - 3: veredicto en `list` y `search`, D-058.
  - 4: `TRUSTFOLD_CATALOG`, D-059.
  - 5: `/verdict`, D-060.
  - 6: modo actualización de `/add-tool`, D-061.
  - 7: `rerun-macos.yml` y timeouts, D-062.
  - 8: documentación, D-063.
  - 9: tercera ejecución reproducible, run 47895530253, D-064.
  - `decided_by` verificable: ADR-0025, D-065.
  - Resumen en inglés: D-066.

  Siguiente: proponer al director la segunda mitad (plugin + más entradas).
- **2026-12-07, sesión cerrada con la espera de la CI interrumpida.** El director interrumpió lo que parecía un proceso de Python colgado. En realidad era la espera de la CI del PR #16 (el script de Python había terminado: commit `6305d58`). Estado al cerrar:
  - `phase3-batch-1` completa y pusheada en el PR #16 (abierto, `6305d58`): puntos 2–9, `decided_by` verificable (ADR-0025, con las correcciones de las dos revisiones de seguridad, D-067) y el resumen en inglés.
  - **Pendiente:** esperar la CI del PR #16 (un rerun manual de macOS si se cancela), mergear y añadir `verdict-author` a los checks obligatorios de `main`.
- **2026-12-08, ADR-0026 y cierre de la primera mitad de Fase 3.** El director acepta ADR-0026: macOS pasa de obligatorio a informativo (supera en parte a ADR-0018 y ADR-0024; deuda 27 cerrada). Fue en el PR #16 junto con la primera mitad (merge `91132f7`). Protección de `main` aplicada con `gh api`: checks obligatorios `test (ubuntu-latest)`, `test (windows-latest)` y `verdict-author`; `strict`, `enforce_admins`, PR obligatorio y sin force push. CI de `main` en `91132f7` (run 48112799215): ubuntu, windows y canarios en verde; macOS en cola, ya informativo. Siguiente: el director aprueba (o no) la segunda mitad (plugin + más entradas).
- **2026-12-08, `verdict-author` en vivo (PR #17).** Primer PR con el check obligatorio: `startup_failure` por la política por defecto de GitHub contra `pull_request_target` en repositorios públicos (desde el 2026-12-02). Por decisión del director, Actions policy acotada a `verdict-author.yml` (D-068).
- **2026-12-08, Fase 3, segunda mitad: plugin y entradas (`phase3-plugin`).** PR #17 mergeado (`0b314c7`) con `verdict-author` en verde como check obligatorio. Por decisión del director, ADR-0027: plugin de Claude Code con binarios por SO en Releases (`release.yml`), hash fijado en `plugin/checksums.txt`, probado en local (lista, búsqueda, comando no permitido y binario alterado rechazados). Tres entradas nuevas con evidencia y `untested`; `claude-code` rechazada por el `curator` (D-069). Deuda 28 abierta. Release `v0.1.0-alpha` (prerelease) publicado desde `005dd35` con la CI del PR #18 en verde en los 5 jobs; sus hashes, fijados en `plugin/checksums.txt`; descarga real probada en Windows (un hash local distinto se rechazó y el binario se borró). Prueba de punta a punta con `claude --plugin-dir` desde otro directorio: la skill `trustfold:trustfold` ejecuta `search` y `show` y la respuesta separa evidencia y veredicto (`untested` = sin juicio humano). En modo headless hay que aprobar la skill (`--allowedTools "Skill(trustfold:trustfold)"`); en una sesión interactiva es el prompt normal. Deuda 29 abierta. Siguiente: prueba del plugin por el director y veredictos.
- **2026-12-08, release desde `main`.** Por orden del director: PR #18 mergeado (`1702752`; checks obligatorios en verde, macOS en cola). Release y tag `v0.1.0-alpha` del commit del PR borrados y rehechos sobre `1702752`, con los checks obligatorios de `main` en verde (run 48125241433). Hashes nuevos fijados en `plugin/checksums.txt`. Deuda 28 sigue abierta; deuda 29 cerrada. Siguiente: el director prueba `/plugin marketplace add IanBertoni/TrustFold`.
- **2026-12-08, veredictos de `playwright-mcp` y `context7`.** Dictados por el director (`partial` los dos, `decided_by: IanBertoni`, `decided_at: 2026-12-08`) y transcritos literalmente con Write + hook (`validate`: 5 archivos, 0 errores). Las primeras `notes` de `context7` contradecían la evidencia de la entrada (33 vulnerabilidades, Token-Permissions, Signed-Releases); el director las sustituyó por otras. Ninguno se apoya en una prueba del sandbox. PR abierto con la cuenta del director.
- **2026-12-08, PR #20 mergeado.** Veredictos `partial` de `playwright-mcp` y `context7` en `main` (`47a0b6c`): primer veredicto que pasa el check obligatorio `verdict-author`. Catálogo: 5 entradas, 3 con veredicto humano. Lección de `context7` registrada. Segunda mitad de Fase 3 entregada; el cierre formal espera el ADR de cierre (ADR-0024), porque el criterio del punto 15 pide una prueba reproducible del sandbox para una entrada nueva y no la hay.
- **2026-12-08, cierre de Fase 3.** El director aprueba reinterpretar el criterio del punto 15 de ADR-0024. ADR-0028 (Aceptada): Fase 3 cerrada con 5 entradas, 3 veredictos humanos, plugin y binarios `v0.1.0-alpha`. `CLAUDE.md` (tabla y fase actual), README y ADR-0024 (línea de estado) actualizados. Guion de la demo en `docs/demo.md`. Siguiente: ensayo de la demo; ADR de alcance de Fase 4 cuando el director lo pida.
