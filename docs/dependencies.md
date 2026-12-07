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

## GitHub Actions: CI (ADR-0017, pieza 1)

Registradas **antes** de añadir el workflow. Fijadas por SHA de commit completo (nunca por tag), resuelto con `gh api repos/<repo>/commits/<tag>`. Evidencia: API de GitHub, **2026-12-07**.

| Acción | Versión → SHA | Propósito | Licencia | Evidencia (2026-12-07) | Configuración | Decisión |
|---|---|---|---|---|---|---|
| `actions/checkout` | v7.0.1 (2026-07-20) → `3d3c42e5aac5ba805825da76410c181273ba90b1` | Traer el código del commit o PR al runner | MIT | Mantenida por GitHub; no archivada; último push 2026-12-04; 9 065 ★; 709 issues abiertas | `persist-credentials: false` (el token no queda en `.git/config`; ningún paso posterior necesita git autenticado) | **En la CI** |
| `actions/setup-go` | v7.1.0 (2026-11-17) → `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` | Instalar exactamente la versión de Go de `go.mod` (1.27.4) | MIT | Mantenida por GitHub; no archivada; último push 2026-12-05; 1 788 ★; 47 issues abiertas | `go-version-file: go.mod`, `cache: false` (dos módulos; la caché no compensa y evita estado compartido entre ejecuciones de PRs) | **En la CI** |

### Alternativas descartadas (CI)

| Alternativa | Motivo |
|---|---|
| `git clone` a mano en un paso `run` | Más código propio para lo mismo, y habría que manejar el token a mano para repos privados. `checkout` es la referencia y la mantiene GitHub. |
| Go preinstalado en la imagen del runner + descarga automática del toolchain (`GOTOOLCHAIN=auto`) | Evitaría `setup-go`, pero depende de que la imagen traiga un Go ≥ 1.21 y no fije `GOTOOLCHAIN=local`, cosa que GitHub puede cambiar sin aviso. `setup-go` fija la versión de forma explícita. |
| `actions/cache` | Innecesaria: dos módulos directos. Menos acciones, menos superficie. |
| Tags flotantes (`@v7`) | Prohibidos (ADR-0017): un tag se puede mover; un SHA no. |

## Herramientas de auditoría (locales, no en tiempo de ejecución ni en la CI)

| Herramienta | Versión | Propósito | Licencia | Evidencia (2026-12-07) | Verificación | Decisión |
|---|---|---|---|---|---|---|
| `gitleaks/gitleaks` | **v8.30.1** (2026-03-21) → commit `83d9cd684c87d95d656c1458ef04895a7f1cbd8e` | Detectar secretos en todo el historial git (auditoría de sanitización tras ADR-0018) | MIT | No archivado; último push 2026-11-25; 31 609 ★; 100+ contribuidores; 584 issues abiertas | Binario oficial `gitleaks_8.30.1_windows_x64.zip` de la release, comprobado con SHA-256 contra `gitleaks_8.30.1_checksums.txt` antes de ejecutarlo; se guarda fuera del repositorio | **Auditoría manual.** No es dependencia del código ni de la CI |

### Alternativas descartadas (auditoría)

| Alternativa | Motivo |
|---|---|
| `go install github.com/gitleaks/gitleaks/v8@v8.30.1` | Compila más código de terceros en local; el binario oficial con checksum es más directo y verificable |
| Imagen Docker `zricethezav/gitleaks:latest` | Etiqueta flotante, y Docker no está comprobado en esta máquina |
| `trufflehog`, `detect-secrets` | Reserva si gitleaks no se pudiera instalar. gitleaks es la referencia pedida y su modo `git` recorre todo el historial |
| Patrones con `grep` (ADR-0018) | Ya se usaron; esta auditoría existe para sustituirlos por una herramienta mantenida con reglas probadas |

## Candidatos rechazados

| Candidato | Evaluado en | Licencia | Evidencia (2026-12-07) | Motivo | Reapertura |
|---|---|---|---|---|---|
| `SteveMonsway/mcp-trust` @ `fa090d567e57dc0da9d8ffce984e6618f0d61632` (especialista MCP, ADR-0017) | [Spike](../spikes/mcp-trust/RESULTS.md), solo lectura por API: no se clonó, instaló ni ejecutó | Apache-2.0 (texto completo; GitHub muestra `NOASSERTION`) | 18 commits, todos el 2026-07-08; 1 contribuidor; 5 meses sin push; 1 ★; paquete `private` sin publicar; releases sin binarios | **Sin mantenimiento** (la política no acepta dependencias abandonadas); habría que instalar su árbol de npm fuera de un sandbox | Actividad sostenida y una distribución publicada ([ADR-0019](decisions/0019-especialista-mcp-tras-sandbox.md)) |

## Sandbox de pruebas (ADR-0021)

Registradas **antes** de escribir `trial.yml`. Evidencia: Docker Hub y API de GitHub, **2026-12-07**.

| Dependencia | Versión fijada | Propósito | Licencia | Evidencia (2026-12-07) | Decisión |
|---|---|---|---|---|---|
| Imagen `node` oficial (Docker Official Images, `nodejs/docker-node`) | `node:24.23.0-bookworm-slim@sha256:f3690d9da7fcdea20facb2f14f08cbd0f6e442164d8b4bae44f11e850597b48f` (índice multiplataforma; amd64 `sha256:8e12e31d…`) | Contenedor de las dos etapas: `npm ci --ignore-scripts` y ejecución sin red; también ejecuta el harness propio (`scripts/sandbox/`) | MIT (Node.js y `docker-node`); base Debian bookworm | `docker-node` no archivado, último push 2026-12-06; tag actualizado 2026-12-01 | **En `trial.yml` y en el autotest de canarios de la CI**. Node 24.23.0 cumple `engines` de `mcp-inspector` (`^24.22.1`) |
| `actions/upload-artifact` | v7.0.2 (2026-10-07) → `cf430e030ddbb5b0abf93d22962f4752f3646cd9` | Subir el registro de cada prueba como artefacto | MIT | Mantenida por GitHub; no archivada; último push 2026-10-07; 4 281 ★ | **En `trial.yml`** |
| Docker Engine, `git`, `jq` | Los de la imagen `ubuntu-24.04` del runner (no se instalan) | Contenedores; obtención del código; generación del registro JSON | Apache-2.0 / GPL-2.0 (herramienta, no se enlaza) / MIT | Provistos por GitHub en la imagen del runner | **Provistos por el runner**; cada registro guarda las versiones de Docker y de la imagen del runner (`ImageOS`, `ImageVersion`) |

### Alternativas descartadas (sandbox)

| Alternativa | Motivo |
|---|---|
| gVisor (`runsc`) | Sin instalación con checksum trivial en el runner; las dos capas (VM desechable + contenedor sin red ni privilegios) cumplen los criterios de ADR-0017 (ADR-0021, corrección 5) |
| `node:24-bookworm-slim` (tag móvil) | Un tag se mueve; se fija la versión exacta y el digest |
| `node:24-bookworm` (completa) | ≈ 1 GB y trae `git` y compiladores que la etapa de ejecución no necesita; más superficie |
| `yq` para leer YAML en el workflow | Dependencia nueva; los archivos de `trials/` son JSON y `jq` ya viene en el runner |
