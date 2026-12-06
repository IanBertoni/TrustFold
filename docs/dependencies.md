# Dependencias directas

Política (principio de `CLAUDE.md`, Nivel B según [ADR-0009](decisions/0009-niveles-de-decision.md)): cada dependencia directa se registra **antes** de añadirla, con su propósito, su licencia (compatible con Apache-2.0), evidencia de mantenimiento observada y las alternativas descartadas. Fase 1: la evidencia se obtiene a mano con la API de GitHub. Cuando exista `trustfold verify`, cada dependencia pasará por él (dogfooding).

Las cifras de evidencia son una **foto del 2026-12-06** (API de GitHub vía `gh`), no se actualizan solas.

## Go: validador y CLI (ADR-0006)

| Módulo | Versión | Propósito | Licencia | Evidencia (2026-12-06) | Deps transitivas | Decisión |
|---|---|---|---|---|---|---|
| `github.com/santhosh-tekuri/jsonschema/v6` | v6.0.3 (2026-08-06) | Validación JSON Schema 2020-12 | Apache-2.0 | No archivado; último push 2026-12-06; 1 304 ★; 49 issues abiertas | `golang.org/x/text` (+ `regexp2` solo en sus tests) | **En producción** (`internal/validator`); confirmada por el trial (251/251 en la suite; ver `spikes/go-jsonschema/RESULTS.md`) |
| `go.yaml.in/yaml/v4` | v4.0.0 (2026-11-04, tras 9 RCs) | Parser YAML con árbol de nodos (detección de anclas y alias) | Apache-2.0 | `yaml/go-yaml`: fork mantenido por la organización YAML; no archivado; último push 2026-12-06 | **Ninguna** | **En producción** (`internal/validator`, D-012); confirmada por el trial (anclas, alias y claves duplicadas rechazadas; `yes` como string) |

### Alternativas descartadas (YAML)

| Módulo | Motivo |
|---|---|
| `gopkg.in/yaml.v3` (`go-yaml/yaml`) | **Repositorio archivado** (último push 2025-04-01). Una herramienta de supply chain no debe empezar con una dependencia abandonada. |
| `go.yaml.in/yaml/v3` v3.0.6 | Línea mantenida (rama v3 activa en 2026-10-13), sin dependencias. **Reserva**: si v4 falla en el trial, se usa esta, con la misma API de nodos. |
| `github.com/goccy/go-yaml` v1.19.2 | MIT, sin dependencias, activo. Descartada por no aportar nada que necesitemos sobre `go.yaml.in` y por estar fuera de la organización que mantiene la especificación. Viable si las dos anteriores fallan. |

## Herramientas externas en tiempo de ejecución (no son módulos Go)

| Herramienta | Versión | Propósito | Licencia | Verificación | Decisión |
|---|---|---|---|---|---|
| OpenSSF Scorecard | **v5.7.0** (2026-11-19) | Motor de evidencia de `trustfold verify` (ADR-0008) | Apache-2.0 | Tarball verificado contra `scorecard_checksums.txt` de la release; **SHA-256 del binario fijado por plataforma** en `internal/evidence/scorecard.go` (6 plataformas, D-031) | En producción. No se versiona en el repo (85 MB); el usuario lo instala y `verify` lo comprueba |
| API REST de GitHub | `2022-11-28` (`X-GitHub-Api-Version`) | Hechos de actividad, licencia y calidad | — | Token del usuario (`GITHUB_AUTH_TOKEN`) | En producción |

`internal/evidence` no añade módulos Go: usa la stdlib y `go.yaml.in/yaml/v4` (ya registrado).
