# ADR-0021 — Diseño del sandbox para veredictos reproducibles

- **Estado:** **Aceptada con correcciones**, 2026-12-07. Aprobado por: director (delegado en el agente, solo esta sesión, ADR-0009). Redactada como Propuesta en la sesión anterior; las correcciones están en "Correcciones al aprobar", al final, y **prevalecen** sobre el texto de arriba donde difieran.
- **Fecha:** 2026-12-07
- **Desarrolla:** la pieza 2 de Fase 2 ([ADR-0017](0017-alcance-fase-2.md), orden de [ADR-0019](0019-especialista-mcp-tras-sandbox.md)) y el criterio de salida de [ADR-0014](0014-cierre-fase-1-sin-veredicto.md) (≥ 1 veredicto humano apoyado en una prueba reproducible).

## Contexto y restricciones

- `CLAUDE.md`: nunca se ejecuta, se clona para ejecutar ni se instala el código de una herramienta evaluada fuera de un sandbox. Un agente nunca decide un veredicto.
- El director trabaja en **Windows**. **No se comprobó** si su máquina tiene Docker, WSL2 o Hyper-V (la comprobación no se pudo hacer en esta sesión), así que el diseño **no puede depender** de la máquina local.
- La CI (ADR-0017, pieza 1) corre en ubuntu, macOS y Windows. Los runners alojados por GitHub son **VMs desechables** (una por job). En `ubuntu-latest`, Docker Engine viene preinstalado; en macOS no hay Docker, y en Windows solo contenedores Windows.
- El repositorio es público (ADR-0018): los runners estándar no cuestan minutos, y los logs son públicos (retención de 90 días por defecto).
- Las herramientas del catálogo son, de momento, servidores MCP y CLIs en Node y Go (`mcp-inspector`, `github-mcp-server`).

## Criterios

Viabilidad sin depender de la máquina del director; aislamiento verificable con tests automáticos; reproducibilidad; coherencia con ADR-0014 y ADR-0017; mínimas dependencias nuevas.

## 1. Tecnología

| Opción | Windows del director | CI | Aislamiento | Reproducible | Dependencias |
|---|---|---|---|---|---|
| Contenedor en la máquina del director (Docker Desktop / Podman) | **Desconocido** (no comprobado); Docker Desktop tiene condiciones de licencia | Sí (ubuntu) | Medio (kernel compartido) | Sí, con imagen por digest | Instalación local |
| VM local (Hyper-V, VirtualBox) | Posible, no comprobado | No | Alto | Difícil (imágenes grandes, sin script estándar) | Alta |
| Windows Sandbox | Solo Windows Pro/Enterprise, no comprobado | **No** | Alto | **No** (sin automatización estable) | Ninguna |
| **Híbrido: VM desechable de GitHub Actions (`ubuntu-latest`) + contenedor endurecido dentro** | **No hace falta nada local** | **Sí: es la propia CI** | **Dos capas:** VM destruida al acabar el job + contenedor sin red ni privilegios | **Sí:** commit de la herramienta, digest de la imagen y versión de la imagen del runner registrados | Docker (ya en el runner), imágenes base por digest, 1 acción para artefactos |

**Propuesta: el híbrido.** Las pruebas corren en un workflow aparte (`trial.yml`), con `workflow_dispatch` (lo lanza una persona con permisos de escritura) sobre `main`. Opcionalmente se puede ejecutar el mismo script en local, con Docker o Podman, si existe; la ejecución que cuenta para un veredicto es la de la CI, por su registro público. **Limitación aceptada:** solo Linux. Una herramienta que solo funcione en Windows o macOS no se puede probar con este sandbox v1.

## 2. Política de red

- **Dos etapas en contenedores distintos:**
  1. **Obtención** (con red): clona la herramienta en el commit fijado (`verification.commit_sha` de la entrada) con las protecciones de `mcp-trust` (sin LFS, sin submódulos, sin la gitconfig del host) y **descarga** sus dependencias **sin ejecutar nada**: `npm ci --ignore-scripts`, `pip download --only-binary=:all:`, `go mod download`. Ningún código de la herramienta se ejecuta en esta etapa.
  2. **Ejecución** (`--network none`): construye y ejecuta la herramienta **sin red**, con lo descargado montado en solo lectura.
- **Lista de salida permitida en v1: vacía.** Una herramienta que necesite red en ejecución (por ejemplo, un servidor MCP que llama a una API) **no se puede probar en v1**; el registro lo dice así. Abrir salida a hosts concretos (proxy de salida con lista) es una extensión con su propio ADR.
- El job no usa secretos: `permissions: {}` (sin `GITHUB_TOKEN` útil), ningún `secrets.*`.

## 3. Aislamiento de disco y de proceso

- Contenedor con `--rm`, `--read-only`, `tmpfs` en `/work` y `/tmp` (con límite de tamaño), **sin montajes del host** salvo el directorio de la etapa 1 en solo lectura y el directorio de salida del registro.
- `--user` no root, `--cap-drop=ALL`, `--security-opt no-new-privileges`, `--pids-limit`, `--memory`, `--cpus` y un tiempo máximo por prueba.
- Sin socket de Docker dentro del contenedor. Sin caché de Actions (`actions/cache`): no hay estado compartido entre pruebas.
- La VM del runner se destruye al terminar el job (garantía de GitHub). El contenedor se elimina antes (`--rm`) y se comprueba.

## 4. Formato del registro de cada prueba

- **Ubicación:** `trials/<tool-id>/<YYYY-MM-DD>-<n>.yaml`, **fuera de `catalog/`**. No cambia `schema.md` en v1.
- **Contrato propio:** `docs/trials.md` + JSON Schema, validado por `trustfold validate`, con fixtures válidos e inválidos (principio 8 aplicado al nuevo contrato).
- **Campos mínimos:** `tool_id`; `repo_url` + `commit_sha`; `trial_definition` (ruta del archivo que define qué se prueba, revisado por PR antes de ejecutarlo); `sandbox_version`; `runner_image` (nombre y versión que reporta el runner); `images[]` (nombre + `sha256` digest); `network: none`; `steps[]` con `command`, `exit_code`, `duration_ms`, `stdout_sha256`, `stderr_sha256` y la salida truncada; `isolation_checks[]` (resultado de cada canario, sección 6); `run_url` y `run_id` de GitHub Actions; `started_at`.
- **Flujo:** el workflow sube el registro como artefacto. Una persona (o el agente, a petición suya) lo descarga con `gh run download` y lo propone por PR. La CI lo valida. Los `sha256` permiten contrastarlo con el log público mientras dure su retención.
- **Reproducibilidad (criterio de ADR-0017):** volver a lanzar la misma definición sobre el mismo `commit_sha` y los mismos digests da los mismos `exit_code` y los mismos `sha256` de salida, salvo campos de tiempo, que la definición declara como variables.

## 5. Proceso de emisión del veredicto

1. Una persona escribe la **definición de la prueba** (`trials/<id>/definition.yaml`): qué parte de la `promise` comprueba y con qué comandos (por ejemplo, para un servidor MCP, arrancarlo por stdio y pedir `initialize` + `tools/list` con un cliente mínimo). Entra por PR.
2. Una persona con permisos lanza `trial.yml` sobre `main`.
3. El registro entra por PR (sección 4).
4. **La persona** lee el registro y la evidencia y decide `fulfilled`, `partial`, `not_fulfilled` o `rejected`. Escribe ella el veredicto, o se lo dicta al agente, que lo transcribe literalmente con `decided_by` = esa persona (ADR-0014). `notes` cita la ruta del registro y el `run_id`. R1 y R2 siguen aplicando.
5. **El agente no decide, no redacta el juicio y no lanza pruebas por su cuenta.**

## 6. Verificación del aislamiento

Antes de cada prueba se ejecutan **canarios** dentro del mismo contenedor de ejecución, con la misma configuración. Si alguno falla, la prueba no se ejecuta (fallo cerrado):

| Canario | Debe |
|---|---|
| Red | Fallar una conexión TCP a una IP pública y la resolución DNS de un nombre público |
| Disco | Fallar una escritura en `/`; no ver `/home/runner` ni el checkout del repositorio; solo poder escribir en `/work` y `/tmp` |
| Privilegios | `id -u` ≠ 0; `CapEff` = 0 y `NoNewPrivs` = 1 en `/proc/self/status` |
| Secretos | No ver variables `GITHUB_TOKEN` ni `ACTIONS_*`; no existir `/var/run/docker.sock` |
| Destrucción | Tras la prueba, `docker ps -a` y `docker volume ls` filtrados por la etiqueta de la prueba salen vacíos |

**Los canarios se prueban a sí mismos:** en la CI normal (no en `trial.yml`), un test arranca el contenedor con una configuración debilitada a propósito (con red, root, con escritura) y exige que los canarios **fallen**. Así se demuestra que detectan lo que dicen detectar.

## 7. Dependencias del sandbox

Se registran en `docs/dependencies.md` **antes** de implementarlo:

- **Docker Engine** de la imagen `ubuntu-latest`: no se instala; se registra la versión que reporte cada ejecución.
- **Imágenes base** fijadas por digest `sha256` (por ejemplo, una de Node 22 y una de Go, *slim*, oficiales), con licencia y evidencia de mantenimiento.
- **`actions/upload-artifact`**, fijada por SHA (para el registro).
- **Ninguna** dependencia nueva en el código Go del validador, salvo el esquema del registro (JSON Schema embebido, como el del catálogo).
- **Opcional, a evaluar al implementar:** gVisor (`runsc`) como *runtime* del contenedor, para no compartir el kernel. Solo si se puede instalar en el runner con checksum y no rompe los canarios.

## Criterios de éxito (para aceptar la implementación)

Los de ADR-0017 (red, disco, reproducibilidad, criterio de salida), concretados así: canarios en verde en cada `trial.yml`; test de canarios debilitados en rojo esperado en la CI; una prueba de `mcp-inspector` o `github-mcp-server` repetida 2 veces con los mismos `sha256`; el registro valida contra su contrato; ninguna herramienta se ejecuta fuera de la etapa 2.

## Consecuencias

- El director no necesita instalar nada para emitir un veredicto apoyado en una prueba.
- Aparecen un contrato nuevo (`trials/`) y un workflow con más superficie de riesgo, mitigada con `permissions: {}`, ejecución manual, sin red y con canarios.
- Una herramienta que necesite red o un SO que no sea Linux queda fuera de v1.

## Correcciones al aprobar (2026-12-07)

Evaluación punto por punto antes de aceptar:

1. **Coherencia de las 7 decisiones** con ADR-0014 y ADR-0017: se sostiene. Una corrección de formato: los archivos de `trials/` son **JSON** (`definition.json` y `<YYYY-MM-DD>-<n>.json`), no YAML. El registro lo genera una máquina con `jq` (incluido en la imagen del runner), y así no hace falta un emisor YAML ni una dependencia nueva. JSON sigue siendo legible y lo valida un JSON Schema.
2. **Criterios ambiguos, corregidos:**
   - "La misma prueba 2 veces con los mismos `sha256`" se concreta: cada paso de la definición declara `compare: true|false`. Se exige igualdad de `exit_code` y de los `sha256` de `stdout` y `stderr` **solo en los pasos `compare: true`**. Un paso de compilación (con tiempos en su salida) se declara `compare: false`.
   - "Versión de la imagen del runner": la VM de GitHub **no se puede fijar por digest**. Se fija la etiqueta `ubuntu-24.04` (no `ubuntu-latest`) y se registran `ImageOS` e `ImageVersion` en cada ejecución. Lo que sí se fija por digest es la imagen del contenedor.
   - "Ninguna herramienta se ejecuta fuera de la etapa 2" se concreta: la etapa 1 solo ejecuta `git` (en el host, sin hooks del repositorio clonado) y `npm ci --ignore-scripts`, que no ejecuta scripts de los paquetes.
3. **Limitaciones** (solo Linux, sin red en ejecución): explícitas. **No bloquean el criterio de salida**: la CLI de `mcp-inspector` se puede probar sin red contra un servidor MCP mínimo propio (`tools/list` y `tools/call` por stdio). **Consecuencia explícita:** `github-mcp-server` necesita la API de GitHub, así que **no** se puede probar en v1.
4. **Vectores de aislamiento:** se añaden 3 canarios a los 5 de la sección 6:
   - **interfaces:** dentro del contenedor solo existe `lo` (no se comparte la red del host);
   - **montajes:** `/trial` (el harness) y `/src` (el código) son de solo lectura;
   - **recursos:** el límite de procesos (`pids.max`) está activo.
   La red cubre también el endpoint de metadatos `169.254.169.254`. Los canarios se ejecutan **dentro del mismo contenedor** que los pasos, como primer acto, y si fallan el contenedor sale con un código propio antes de ejecutar nada de la herramienta.
5. **Dependencias:** se registran antes de usarlas. **gVisor no se usa en v1**: no tiene una instalación con checksum trivial en el runner, y las dos capas (VM desechable + contenedor sin red ni privilegios) cumplen los criterios. Docker, `git` y `jq` vienen con la imagen del runner: se registran como "provistos por el runner", con su versión en cada registro.
6. **Recogida de evidencia (tras la revisión de seguridad del PR #6):** en el primer borrador, los pasos de la herramienta corrían en el mismo contenedor y con el mismo usuario que el harness, y con escritura en `/out`. Así la herramienta podía falsificar `isolation.json` o dejar un *symlink* para que el host leyera y publicara un archivo suyo. Se corrige así: **la evidencia la recoge solo el host.** Los canarios corren en un contenedor propio, **con los mismos flags** que cada paso (una única función, `sandbox_run`), y su resultado sale por stdout. Cada paso corre en su propio contenedor, y el host captura stdout, stderr y el código de salida con redirecciones a archivos que crea él mismo. La herramienta solo escribe en `/work`, un directorio temporal del host que nunca se lee como evidencia (sustituye al `tmpfs` de la sección 3, porque la compilación debe persistir entre pasos). En la etapa 1 se borran los `.npmrc` del proyecto (podrían fijar `node-options` y ejecutar código en `npm`), se fija `--registry` y se rechazan los lockfiles con dependencias que no vengan del registro de npm.

## Condición de supersesión

Reabrir si los canarios no se pueden hacer fiables en `ubuntu-latest`; si GitHub cambia la naturaleza desechable de sus runners; o si hace falta red en ejecución para probar la mayoría de las herramientas del catálogo.
