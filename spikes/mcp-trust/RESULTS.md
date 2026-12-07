# Spike: `mcp-trust` como especialista MCP (ADR-0017, pieza 2)

- **Fecha:** 2026-12-07
- **Objetivo:** confirmar, antes de integrarlo en `verify`, (1) registro como dependencia, (2) licencia compatible, (3) salida estable, (4) que no ejecuta el código que analiza, y (5) que su salida se puede mapear al bloque `verification` de forma determinista.
- **Objeto:** `SteveMonsway/mcp-trust`, rama `main` en `fa090d567e57dc0da9d8ffce984e6618f0d61632` (único commit de cabeza observado; los tags `v1` y `v0.5.4` no tienen binarios).
- **Método:** solo lectura, con la API de GitHub (`gh api …/contents?ref=<SHA>`). **No se clonó, no se instaló y no se ejecutó nada**, ni `mcp-trust` ni ningún servidor MCP.

## Resultado: **RECHAZADO como dependencia** (falla la política de dependencias)

| # | Punto | Resultado | Evidencia |
|---|---|---|---|
| 1 | Registro en `dependencies.md` | **Hecho, como candidato rechazado** | Registrado antes de cualquier instalación; no se instala |
| 2 | Licencia | **PASA** | `LICENSE`: texto Apache-2.0 completo, con el apéndice rellenado ("Copyright 2026 MCP Trust contributors"); `package.json`: `"license": "Apache-2.0"`. GitHub muestra `NOASSERTION`, probablemente porque no reconoce el apéndice rellenado; el texto es Apache-2.0, compatible |
| 3 | Salida estable (2 ejecuciones) | **NO EVALUADO** | Exige ejecutarlo, y eso exige instalarlo (ver "Por qué no se ejecutó"). Indicios estáticos: `renderJson` = `JSON.stringify(result)`; cada hallazgo lleva `fingerprint`; el resultado incluye `generatedAt` y `startedAt` (marcas de tiempo que habría que normalizar) |
| 4 | No ejecuta el código analizado | **PASA por revisión de código** (no observado en ejecución) | Ver "Revisión de ejecución" |
| 5 | Mapeo determinista | **VIABLE en el papel, no probado** | `ScanResult` tiene `decision` (`APPROVE` / `APPROVE_WITH_RESTRICTIONS` / `NEEDS_REVIEW` / `BLOCK`), `score`, `subscores` y hallazgos con severidad (`info`…`critical`), `category` y `fingerprint`: se podrían mapear como Scorecard (ADR-0013). Sin salidas reales grabadas no hay fixtures |

### Motivo del rechazo: mantenimiento (política de `dependencies.md` / `CONTRIBUTING.md` §5)

| Señal (API de GitHub, 2026-12-07) | Valor |
|---|---|
| Commits en `main` | **18, todos el 2026-07-08** entre 10:58 y 18:45 UTC |
| Último push | 2026-07-08 (**5 meses sin actividad**) |
| Contribuidores | 1 |
| Estrellas / issues abiertas | 1 / 0 |
| Distribución | `"private": true` en `package.json` (no publicado en npm); releases `v1` y `v0.5.4` sin artefactos |
| Requisitos | Node ≥ 22, pnpm 11, `semgrep` (Python) para las reglas AST; sin `semgrep`, la cobertura AST queda en `not_available` |

La política dice que no se aceptan dependencias abandonadas o sin mantenimiento. Un repositorio escrito en una sola jornada y sin actividad durante 5 meses, de un único autor y sin distribución publicada, no da garantías de mantenimiento para un motor de evidencia, que además fija la versión de mapeo del catálogo (D-015). ADR-0008 ya lo señalaba como riesgo ("un mantenedor, v0.x").

### Por qué no se ejecutó

Para obtener los puntos 3 y 5 habría que clonar el repositorio y hacer `pnpm install` + `build`: se instalaría todo su árbol de dependencias de npm (con sus scripts de instalación) en la máquina del director, **fuera de un sandbox**, para una herramienta que ya falla la política. `CLAUDE.md` prohíbe instalar código de una herramienta evaluada fuera de un sandbox; aunque `mcp-trust` se evalúa como dependencia y no como entrada del catálogo, el riesgo es el mismo. No hay binario con checksum como en el caso de Scorecard (D-031).

## Revisión de ejecución (punto 4)

Se buscaron en todos los `packages/*/src/*.ts` (sin tests) los usos de `child_process`, `spawn`, `exec*`, `fork`, `npm install/pack/ci`, `pnpm` y `git clone`. Procesos que lanza:

| Dónde | Qué | ¿Ejecuta el código analizado? |
|---|---|---|
| `resolvers/github-resolver.ts` | `git clone --depth 1 --filter=blob:limit=10m --no-tags`, con LFS neutralizado (`filter.lfs.smudge=cat`, `GIT_LFS_SKIP_SMUDGE=1`), sin `HOME` (sin la gitconfig del host), sin config del sistema y sin prompts; luego `git rev-parse HEAD` | No: `git clone` no ejecuta hooks del repositorio clonado, y no recursa submódulos |
| `resolvers/npm-resolver.ts` | Solo metadatos del registro de npm ("best-effort, no throw"); ningún `npm install` | No |
| `static-scanner/semgrep-runner.ts` | `semgrep --json --metrics off … .` sobre el directorio clonado | No: Semgrep lee archivos |
| `static-scanner/semgrep.ts` | `semgrep --version`, `docker version` (sondas de disponibilidad) | No |
| `introspection/*` | Arranca el servidor MCP por stdio para listar sus herramientas | **Sí, pero solo con `--introspect`**. `cli/src/index.ts`: `noExec: !introspect`. `introspection/policy.ts`: sin `--introspect`, nunca; con él y sin `--sandbox docker`, solo rutas de fixtures de confianza (`mock-mcp-servers`, `examples`, `fixtures/mcp`); un objetivo real sin sandbox se rechaza (`skipped_real_target_no_sandbox`) |
| `cli/commands/bench.ts` | `spawn(process.execPath, …)`: el propio CLI para el benchmark | No (es `mcp-trust`, no el servidor) |

**Conclusión del punto 4:** con las opciones por defecto el análisis es estático. La introspección es opcional y está bien acotada. Pero es una conclusión de lectura de código: no se observaron procesos en ejecución.

## Decisión

- `mcp-trust` **no se integra** y no se instala. Queda registrado como candidato rechazado en `docs/dependencies.md`.
- El diseño de `mcp-trust` (clonado endurecido, introspección solo en sandbox, decisión discreta + hallazgos con `fingerprint`) es una buena referencia para elegir o evaluar alternativas.
- Consecuencia para ADR-0017: ver [ADR-0019](../../docs/decisions/0019-especialista-mcp-tras-sandbox.md).

No hay `testdata/mcp-trust/`: no se produjo ninguna salida real que grabar.
