# Progreso: TrustFold

> Tablero vivo. Se actualiza al final de cada sesión con `/session-end`. La bitácora va al final y es breve.

## Milestone actual

**Fase 0: Cimientos.** Contratos, configuración de agente y ADRs. Sin código.
Estado: **completada a falta de la revisión del director** (ver "Bloqueado por el director").

## Hecho

- `CLAUDE.md`: misión, principios, no-goals, mapa, contratos, workflow y prohibiciones.
- `.claude/settings.json`: permisos (allow/ask/deny) y hooks:
  - `SessionStart` inyecta este archivo.
  - `PreToolUse` en `Write` valida contra el schema cualquier escritura en `catalog/` (validador provisional basado en prompt; ver preguntas).
  - `Edit` denegado en `catalog/**` para que el hook vea siempre el archivo completo.
- Comandos: `/add-tool`, `/verify`, `/session-end`.
- Subagentes: `verifier` y `curator`, ambos de solo lectura.
- Skill: `verification-procedure` (manual en Fase 0).
- `docs/`: `architecture.md`, `schema.md` (v0.1.0), `verification.md`, `glossary.md`.
- ADRs: 0001 misión · 0002 licencia Apache-2.0 · 0003 modelo de verificación · 0004 MVP sin servidor MCP · 0005 renombre a TrustFold.
- `README.md` (en inglés, con las palabras clave de descubrimiento).

## Bloqueado por el director

1. **Revisar y aprobar** los archivos de esta sesión. No hay commit: el directorio local `D:\Moved\TrustFold` **no es un repositorio git**.
2. Indicar cómo enlazar esta carpeta con el repo existente `Tool-trust` (¿clonar y copiar?, ¿`git init` + remote?).
3. Renombrar el repo en GitHub a `TrustFold` y pegar el About y los topics propuestos en ADR-0005.
4. Añadir `LICENSE` con el texto canónico de Apache-2.0 (selector de licencias de GitHub). No se escribió de memoria a propósito.

## Siguiente (Fase 1, cuando el director la abra)

1. Generar el validador determinista (JSON Schema + reglas R1–R6) desde `docs/schema.md` y sustituir con él el hook de prompt.
2. Hook de bloqueo de commits (pre-commit) que ejecute ese validador.
3. Evaluar motores de evidencia: HarnessKit, `forge verify`, `mcp-trust` (criterios en `docs/verification.md`). Un ADR con la elección.
4. CLI de solo lectura: `list`, `show`, `search`, `validate`.
5. Primeras 3 entradas reales vía `/add-tool` para probar el flujo de punta a punta.

## Decisiones tomadas

| Decisión | ADR |
|---|---|
| Misión y no-goals | [0001](docs/decisions/0001-mision.md) |
| Licencia Apache-2.0 | [0002](docs/decisions/0002-licencia.md) |
| Evidencia automática separada del veredicto humano | [0003](docs/decisions/0003-modelo-de-verificacion.md) |
| MVP = catálogo + CLI + plugin de Claude Code; MCP después | [0004](docs/decisions/0004-mvp-capa-de-exposicion.md) |
| Nombre TrustFold (colisión con ToolTrust) | [0005](docs/decisions/0005-renombre-trustfold.md) |
| Catálogo en YAML, un archivo por entrada | [schema.md](docs/schema.md) (sin ADR propio; ¿lo merece?) |
| Docs internos en español; README y About en inglés (descubrimiento) | Pendiente de confirmar por el director |

## Preguntas abiertas

- **Hook de schema en Fase 0:** es un hook `prompt` (lo evalúa un modelo), no determinista. Sirve de red de seguridad hasta Fase 1, pero no es una garantía. ¿Es aceptable como provisional?
- **Recordatorio de cierre:** el hook `SessionStart` recuerda ejecutar `/session-end`, pero ningún hook obliga a actualizar `progress.md` al salir (el evento `SessionEnd` no puede interactuar con el agente). Fase 1: comprobación en pre-commit de que `progress.md` cambió.
- **Bash puede saltarse el hook** escribiendo en `catalog/` con redirecciones. Está prohibido en `CLAUDE.md`; el pre-commit de Fase 1 lo cerrará de verdad.
- ¿Licencia distinta para los datos del catálogo (CC-BY-4.0)? (ADR-0002)
- ¿Disponibilidad del nombre TrustFold en npm/PyPI? No comprobada.
- Afirmaciones sobre HarnessKit, `forge verify` y `mcp-trust` tomadas del brief, sin verificar.

## Bitácora

- **2026-12-06, Fase 0 (sesión 1).** Objetivo: cimientos lógicos y de configuración. Resultado: CLAUDE.md, capa `.claude/`, docs, 5 ADRs, este tablero y README. Sin código, sin dependencias, sin commit. Siguiente: revisión del director y enlazar con el repo git.
