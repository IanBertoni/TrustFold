# ADR-0027 — Plugin de Claude Code con binarios publicados en GitHub Releases

- **Estado:** Aceptada, 2026-12-08. Decidido por: **director** (binarios en Releases en lugar de `go build` en la máquina del usuario); diseño redactado por el agente por delegación explícita limitada a esta sesión (ADR-0009).
- **Fecha:** 2026-12-08
- **Desarrolla:** [ADR-0004](0004-mvp-capa-de-exposicion.md) (el plugin de Claude Code forma parte del MVP) y el punto 13 de [ADR-0024](0024-alcance-fase-3.md) (segunda mitad de la Fase 3, aprobada por el director el 2026-12-08).

## Contexto

El plugin tiene que dejar que un agente consulte el catálogo (`list`, `show`, `search`) sin salir de la sesión. La CLI está en Go. El público del plugin no tiene por qué tener Go instalado: exigir `go build` rompe la instalación y el criterio de "producto serio" de ADR-0024.

## Opciones evaluadas

| Opción | Qué necesita el usuario | Problemas |
|---|---|---|
| A. `go build` en el primer uso | Go 1.27 | Excluye a quien no programa en Go |
| **B. Binarios por SO en GitHub Releases** | `bash` y `curl` (Git Bash en Windows, que Claude Code ya exige) | Hay que publicar releases y fijar sus hashes en el plugin |
| C. Servidor MCP propio | — | Fuera de alcance hasta la Fase 4 (ADR-0004, ADR-0024) |

## Decisión

**Opción B.**

1. **Release.** `.github/workflows/release.yml` se dispara al empujar un tag `v*`. Ejecuta `go test ./...` y, solo si pasa, compila con el build único de ADR-0016 (`CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`) para `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64` y `windows/amd64`, calcula `checksums.txt` (SHA-256) y publica todo con `gh release create`. Un tag con guion (`v0.1.0-alpha`) se publica como *prerelease*. `contents: write` solo en ese job; acciones fijadas por SHA, las mismas que la CI. No se publica un release sin la CI del commit en verde.
2. **Plugin.** La raíz del repositorio es a la vez el marketplace y el plugin (`.claude-plugin/marketplace.json` con `source: "./"` y `.claude-plugin/plugin.json`). Así el plugin lleva dentro el catálogo (`catalog/tools/`) y una actualización del plugin trae el catálogo nuevo. El plugin solo expone una skill, `plugin/skills/trustfold/`. La capa `.claude/` del repo no forma parte del plugin.
3. **Ejecución.** La skill ejecuta `plugin/trustfold.sh`, que:
   - solo acepta `list`, `show` y `search` (el plugin es de solo lectura);
   - detecta SO y arquitectura, y descarga una vez el binario de la versión fijada en el script a `~/.cache/trustfold/<versión>/`;
   - **antes de cada ejecución** compara su SHA-256 con el valor **fijado en el propio plugin** (`plugin/checksums.txt`), no con el `checksums.txt` del release, que vendría del mismo sitio que el binario. Si no coincide, lo borra y no lo ejecuta;
   - lo ejecuta con `TRUSTFOLD_CATALOG` apuntando al catálogo del plugin.
4. **Versionado.** La versión del binario va fijada en `plugin/trustfold.sh` y sus hashes en `plugin/checksums.txt`. Cambiar de release exige cambiar ambos en el mismo PR. `plugin.json` no fija `version`, para que cada commit de `main` sea una versión del plugin y `claude plugin update` traiga el catálogo nuevo.

## Consecuencias

- Instalación sin Go: `/plugin marketplace add IanBertoni/TrustFold` y `/plugin install trustfold@trustfold`. Requisitos: `bash`, `curl` y `sha256sum` o `shasum`.
- Sin binario para `windows/arm64` ni otros SO: el script falla con un mensaje claro.
- Sin dependencias nuevas: `gh` ya está en los runners de GitHub y `curl` en los sistemas de los usuarios.
- El primer release, `v0.1.0-alpha`, se publica desde el commit del PR del plugin una vez su CI está en verde, para poder probar el plugin antes del merge.
- La autenticidad del binario descansa en el hash fijado en el repositorio, que solo cambia por PR con la CI en verde (ADR-0018). No hay firma criptográfica de los binarios.

## Condición de supersesión

- Reabrir si hace falta firmar los binarios (por ejemplo, con attestations de GitHub o Sigstore), si se añade el servidor MCP (Fase 4) o si los usuarios necesitan otros SO o arquitecturas.
