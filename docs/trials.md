# Contrato de las pruebas en sandbox (`trials/`)

- **Versión del contrato:** `trial_version: "1"`. Decisión: [ADR-0021](decisions/0021-diseno-del-sandbox.md) (aceptada con correcciones).
- **Validador:** `bin/trustfold validate-trials [dir]` (por defecto, `trials/` contra `catalog/tools/`), que corre en la CI de cada PR. JSON Schema: `internal/validator/trial.schema.json`; reglas T1–T4 y R7 en Go (`internal/validator/trials.go`). Fixtures: `internal/validator/testdata/trials/` (uno válido y un caso inválido por regla).
- **Qué no es:** un veredicto. Un registro es **evidencia** de lo que pasó al ejecutar la herramienta en el sandbox. El veredicto lo decide una persona (sección "Del registro al veredicto").

## Ubicación

```
trials/<tool-id>/definition.json          qué se prueba (lo escribe una persona, entra por PR)
trials/<tool-id>/<YYYY-MM-DD>-<n>.json    un registro por ejecución (lo genera trial.yml; entra por PR)
trials/<tool-id>/<otros archivos>         auxiliares que la definición monta en /trial/def (p. ej. un servidor MCP de prueba propio)
```

`<tool-id>` es un `id` del catálogo. `<n>` es el `run_id` de GitHub Actions. Fuera de `catalog/`: **no cambia `schema.md`**.

## `definition.json`

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `trial_version` | `"1"` | sí | Versión del contrato. |
| `tool_id` | string | sí | `id` del catálogo; igual al nombre del directorio (T1). |
| `repo_url` | string | sí | `https://github.com/<owner>/<repo>`; igual al `repo_url` de la entrada (T2). |
| `commit_sha` | string (40 hex) | sí | Igual a `verification.commit_sha` de la entrada (T2): se prueba el commit cuya evidencia está en el catálogo. |
| `promise_part` | string | sí | Qué parte de la `promise` comprueba esta prueba, y qué parte **no**. |
| `image` | string | sí | Imagen del contenedor **con digest** (`nombre:tag@sha256:…`). En v1 debe ser la imagen fijada en `scripts/sandbox/run.sh`. |
| `fetch.npm_ci_dirs` | string[] | sí | Directorios (relativos al repositorio) donde la etapa 1 ejecuta `npm ci --ignore-scripts`. Puede estar vacío. |
| `steps[]` | objeto[] | sí (≥ 1) | Pasos de la etapa 2, en orden. |
| `steps[].name` | string | sí | `[a-z0-9-]+`. |
| `steps[].argv` | string[] | sí | Programa y argumentos, sin shell. |
| `steps[].cwd` | string | no | Directorio relativo al repositorio copiado en `/work/src`; sin `..`. Por defecto, `.`. |
| `steps[].compare` | bool | sí | `true`: la salida debe ser idéntica entre ejecuciones (reproducibilidad). `false`: salida con tiempos u otros datos variables (p. ej. una compilación). |
| `steps[].timeout_s` | int 1–1800 | no | Por defecto, 120. |

## Registro `<YYYY-MM-DD>-<n>.json`

| Campo | Descripción |
|---|---|
| `trial_version`, `tool_id`, `repo_url`, `commit_sha` | Copiados de la definición. `tool_id` y `repo_url` deben coincidir con ella (T3). |
| `definition_sha256` | SHA-256 de `definition.json` tal como se ejecutó. |
| `sandbox.harness_sha256` | SHA-256 de `scripts/sandbox/harness.mjs` seguido de `scripts/sandbox/run.sh`. |
| `sandbox.image` | Imagen con digest. |
| `sandbox.network` | Siempre `"none"`. |
| `sandbox.runner_os`, `sandbox.runner_image_version` | `ImageOS` e `ImageVersion` del runner: la VM no se puede fijar por digest. |
| `sandbox.docker_version` | Versión del Docker Engine del runner. |
| `run.id`, `run.attempt`, `run.url`, `run.workflow_sha`, `run.started_at` | La ejecución de GitHub Actions que lo produjo (enlace público; los logs se conservan 90 días por defecto). |
| `isolation_checks[]` | `{name, passed, detail}` de cada canario. **Todos con `passed: true`**: un registro con un canario fallido no es válido (y `trial.yml` no lo genera). |
| `steps[]` | Por paso: `name`, `argv`, `compare`, `exit_code`, `duration_ms`, `stdout_sha256`, `stderr_sha256` y los primeros 4 000 bytes de cada salida (`*_excerpt`). |

## Reglas

1. **T1:** el directorio es un `id` del catálogo, y `definition.json` tiene ese `tool_id`.
2. **T2:** `definition.json` tiene el `repo_url` de la entrada y su `verification.commit_sha`. Si la entrada se re-verifica en otro commit, la definición se actualiza.
3. **T3:** cada registro tiene el `tool_id` del directorio y el `repo_url` de la definición.
4. **T4:** todo `.json` que no sea `definition.json` es un registro con nombre `<YYYY-MM-DD>-<n>.json`.
5. **R7** (de `schema.md`) aplica a definiciones y registros: ninguna credencial con formato reconocible, **tampoco en la salida capturada** de la herramienta.

## Reproducibilidad

Dos registros del mismo `definition_sha256` reproducen la prueba si, en **cada paso con `compare: true`**, coinciden `exit_code`, `stdout_sha256` y `stderr_sha256`. Los pasos `compare: false` no se comparan.

## Cómo se ejecuta

1. Una persona escribe `trials/<id>/definition.json` (y, si hace falta, sus auxiliares) y lo propone por PR.
2. Una persona con permisos de escritura lanza `trial.yml` (`gh workflow run trial.yml -f tool_id=<id>`).
3. **Etapa 1** (con red): `git` trae el commit fijado (sin hooks, sin LFS, sin submódulos). Se borran los `.npmrc` del proyecto, se rechazan los lockfiles con dependencias que no vengan de `https://registry.npmjs.org/`, y `npm ci --ignore-scripts --registry=…` descarga dependencias. No se ejecuta código de la herramienta.
4. **Etapa 2** (`--network none`, raíz de solo lectura, sin privilegios ni capacidades, `/src` y `/trial` de solo lectura, `/tmp` en memoria y `/work` como directorio temporal del host): los **canarios** corren primero, en un contenedor con **los mismos flags** que cada paso. Si uno falla, el contenedor sale con 42, **ningún paso se ejecuta** y el workflow falla con "Isolation check failed". Después, cada paso corre en su propio contenedor. **La evidencia la recoge solo el host:** stdout, stderr y el código de salida salen de los flujos de Docker hacia archivos que crea el host. Nada que escriba la herramienta se lee como evidencia (ADR-0021, corrección 6). La CI (`sandbox-canaries`) comprueba en cada PR que cada vector debilitado (red, root, raíz escribible, secreto en el entorno) se detecta.
5. El registro se valida con `validate-trials` y se sube como artefacto. Una persona (o el agente, a petición suya) lo descarga con `gh run download` y lo propone por PR.

## Del registro al veredicto

1. Una persona lee el registro y la evidencia de la entrada.
2. **Ella decide** `fulfilled`, `partial`, `not_fulfilled` o `rejected`, teniendo en cuenta qué parte de la promesa se probó (`promise_part`).
3. Escribe el veredicto ella misma, o lo dicta y el agente lo transcribe **literalmente** con `decided_by` = esa persona (ADR-0014). `notes` cita la ruta del registro y el `run_id`. R1 y R2 siguen aplicando. **El PR lo abre esa persona:** la CI (`verdict-author`) rechaza un veredicto cuyo `decided_by` no sea el autor del PR (ADR-0025).
4. El agente no decide, no redacta el juicio y no lanza pruebas por iniciativa propia.

## Límites (v1)

- Solo Linux (`ubuntu-24.04`) y herramientas de Node (`npm ci`).
- Sin red en la etapa 2: una herramienta que necesite red al ejecutarse (por ejemplo, `github-mcp-server`, que llama a la API de GitHub) no se puede probar en v1.
