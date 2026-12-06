# Progreso: TrustFold

> Tablero vivo. Se actualiza al final de cada sesión con `/session-end`. La bitácora va al final y es breve.

## Milestone actual

**Fase 0: Cimientos. COMPLETADA (2026-12-06).** A la espera de que el director abra la Fase 1.
Repositorio: https://github.com/IanBertoni/TrustFold

## Hecho

- `CLAUDE.md`: misión, principios, no-goals, mapa, contratos, workflow y prohibiciones.
- `.claude/settings.json`: permisos (allow/ask/deny) y hooks:
  - `SessionStart` inyecta este archivo.
  - `PreToolUse` en `Write` valida contra el schema cualquier escritura en `catalog/` (provisional, basado en prompt).
  - `Edit` denegado en `catalog/**` para que el hook vea siempre el archivo completo.
  - git en allow solo con comandos exactos (`git status`, `git diff`, `git diff --stat`, `git log --oneline`), tras una revisión de seguridad que detectó que `git diff*` permitía `--output`, `--ext-diff` y `--no-index`.
- Comandos `/add-tool`, `/verify`, `/session-end`; subagentes `verifier` y `curator` (solo lectura); skill `verification-procedure`.
- `docs/`: `architecture.md`, `schema.md` (v0.1.0), `verification.md`, `glossary.md`, ADRs 0001–0005.
- `README.md` en inglés con las palabras clave de descubrimiento.
- `LICENSE`: texto canónico de la ASF (`https://www.apache.org/licenses/LICENSE-2.0.txt`), sin editar. 11 358 bytes, SHA-256 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`.
- Repositorio renombrado a `IanBertoni/TrustFold`; About (ADR-0005) y topics `mcp`, `claude-code`, `ai-agents`, `tool-registry`, `supply-chain-security`, `developer-tools` aplicados con `gh`.
- `.gitignore` para secretos (`.env`, `.env.*`, `*.pem`, `*.key`) y `settings.local.json`.
- **Verificación empírica de los deny de secretos (2026-12-06):** con un `.env.test` inocuo, la regla `Read(.env.*)` bloqueó Write, Grep con ruta explícita (`Permission to read ... has been denied`), y la Bash que lo nombraba. Grep y Glob sobre todo el repo no lo devolvieron, mientras que un control sobre `.claude/` sí encontraba archivos. **No se necesitan reglas extra para Grep/Glob.** Matiz: la existencia del archivo no se pudo comprobar de forma independiente, porque la Bash también estaba bloqueada; lo creó el director con `!`.
- Herramienta local: `gh` 2.106.1 instalado con winget y autenticado como `IanBertoni` (scope `repo`).

## Deuda técnica (a resolver en Fase 1)

1. **Validación de schema no determinista:** el hook de `catalog/` lo evalúa un modelo. Sustituir por un validador generado desde `schema.md`.
2. **`progress.md` no forzable al cierre:** solo hay un recordatorio en `SessionStart`. Cerrarlo con una comprobación en pre-commit.
3. **Bash puede escribir en `catalog/` sin pasar por el hook:** solo lo impide `CLAUDE.md`. Cerrarlo con validación en pre-commit y en CI.
4. **Patrones de secretos fuera de las reglas deny:** `*.pem`, `*.key` y `secrets.*` están en `.gitignore` pero no tienen reglas `Read` deny. Añadirlas si aparecen en el repo.
5. **`gh` fuera del PATH de la sesión del agente** hasta reiniciar la terminal (se usó la ruta completa).

## Próximo paso: propuesta de alcance de Fase 1 (pendiente de aprobación del director)

**Objetivo:** que una herramienta real entre al catálogo de punta a punta con validación determinista.

1. **Validador:** JSON Schema generado desde `docs/schema.md` + reglas cruzadas R1–R6. Sustituye el hook de prompt y se ejecuta en pre-commit (cierra las deudas 1–3).
2. **Motores de evidencia:** evaluar HarnessKit, `forge verify` y `mcp-trust` con los criterios de `docs/verification.md`; elegir uno en un ADR-0006.
3. **CLI de solo lectura:** `list`, `show`, `search`, `validate` (ADR-0004).
4. **Tres entradas reales** vía `/add-tool`, con veredicto humano en al menos una.
5. **Fuera de alcance:** servidor MCP, publicación en npm/PyPI, CI (Fase 2).

Decisiones que el director debe tomar al abrir la Fase 1: lenguaje de implementación (Python o TypeScript) y si los datos del catálogo llevan una licencia propia (CC-BY-4.0).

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

## Preguntas abiertas

- ¿Licencia distinta para los datos del catálogo (CC-BY-4.0)? (ADR-0002)
- ¿Disponibilidad del nombre TrustFold en npm/PyPI? No comprobada.
- Afirmaciones sobre HarnessKit, `forge verify` y `mcp-trust` tomadas del brief, sin verificar.

## Bitácora

- **2026-12-06, Fase 0 (sesión 1).** Cimientos: CLAUDE.md, `.claude/`, docs, ADRs, tablero, README. Commit inicial `5fb2aae`.
- **2026-12-06, cierre de Fase 0.** LICENSE canónica, About y topics vía `gh`, permisos git endurecidos, deny de secretos verificado empíricamente, `.gitignore`. Siguiente: aprobación del alcance de Fase 1.
