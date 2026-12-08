# Verificación: evidencia automática y veredicto humano

Decisión de base: [ADR-0003](decisions/0003-modelo-de-verificacion.md). Contrato de campos: [schema.md](schema.md).

## Dos preguntas distintas

| | Evidencia automática (`verification`) | Veredicto humano (`verdict`) |
|---|---|---|
| Pregunta | ¿Está el repositorio sano, licenciado y libre de riesgos conocidos? | ¿Hace lo que prometía la fuente? |
| Quién la produce | Motores externos, orquestados por el subagente `verifier` | Una persona identificada (`decided_by`) |
| Naturaleza | Reproducible, fechada y atada a un `commit_sha`; caduca | Subjetiva, atribuida y razonada en `notes` |
| Puede bloquear | Sí: evidencia ausente impide un veredicto positivo (R1) | No bloquea la evidencia |

Un score de seguridad alto **no** implica `fulfilled`. Una herramienta segura puede no cumplir su promesa, y una que la cumple puede ser arriesgada.

## Dimensiones de evidencia

1. **Actividad:** último commit, archivado, issues abiertas, contribuidores recientes. Fuente: API del host (GitHub).
2. **Licencia:** identificador SPDX y si es aprobada por OSI.
3. **Seguridad:** score y hallazgos de un motor externo, guardados con su escala original.
4. **Calidad:** tests, CI, README, releases.

## Canalización (implementada: ADR-0012, ADR-0013, ADR-0021)

```
URL ──► normalizar y comprobar que existe ──► fijar commit_sha
     ──► motores de evidencia (lectura; código de terceros solo en sandbox)
     ──► informe del verifier (no escribe el catálogo)
     ──► revisión del curator contra CLAUDE.md
     ──► /add-tool escribe la entrada ──► hook valida el schema ──► PR con la CI en verde
     ──► (opcional) prueba en el sandbox: trial.yml ──► registro en trials/ por PR
     ──► una persona decide el veredicto ──► /verdict lo transcribe ──► PR de esa persona
```

`/add-tool` también re-verifica una entrada existente: sustituye el bloque `verification` y nunca toca el veredicto (D-061).

Reglas:

- **Ningún paso ejecuta código del repositorio evaluado fuera de un sandbox.** El análisis estático y los metadatos de la API van primero.
- Si un motor falla, `verification.status = failed` y se registra qué motor falló. No se rellena a mano.
- La evidencia caduca. Ver "Caducidad de la evidencia".

### Caducidad de la evidencia

Una entrada debe re-verificarse si se cumple cualquiera de estas condiciones:

1. `checked_at` tiene más de 90 días (umbral provisional).
2. El commit de la rama por defecto del repo ya no es `commit_sha`.
3. **Cambió la versión fijada de un motor o la tabla de mapeo de su salida** ([D-015](decisions/derivations.md)). Cualquier versión, no solo la mayor: una versión menor también puede cambiar cómo puntúa un check. Al subir la versión se re-verifican **todas** las entradas en el mismo cambio, para que el catálogo no mezcle scores de versiones distintas.

Si Scorecard cambia de formato o de API: la versión fijada aísla al catálogo (ADR-0008). Subir la versión es un cambio deliberado: salidas grabadas nuevas + tabla revisada + `engines[].version` + re-verificación (condición 3). Si la versión fijada deja de funcionar, las verificaciones terminan en `failed`, nunca se rellenan a mano, y la subida se vuelve obligatoria.

## Motores de evidencia

Elección, investigación, mapeo al schema y estrategia de degradación: **[ADR-0008](decisions/0008-motores-de-evidencia.md)**.

- En uso: OpenSSF Scorecard (versión fijada) + API de GitHub para hechos.
- Especialista MCP: **sin candidato**. `mcp-trust` se descartó por falta de mantenimiento ([ADR-0019](decisions/0019-especialista-mcp-tras-sandbox.md)), y la pieza queda fuera del alcance de la Fase 3 ([ADR-0024](decisions/0024-alcance-fase-3.md)).
- Pruebas que ejecutan la herramienta: solo en el sandbox ([ADR-0021](decisions/0021-diseno-del-sandbox.md), [`trials.md`](trials.md)). Producen evidencia, nunca veredicto.
- Los motores **no** corren en el hook pre-commit; solo bajo demanda (`/verify`).

Criterios para cualquier motor nuevo: licencia compatible con Apache-2.0; ejecutable sin enviar código a terceros; salida estructurada (JSON); versión identificable para `engines[].version`; que no ejecute el código analizado.

## `trustfold verify` (Fase 1, ADR-0008 + ADR-0013)

```
export GITHUB_AUTH_TOKEN="$(gh auth token)"
bin/trustfold verify [--scorecard <ruta>] [--timeout 5m] <id | https://github.com/owner/repo>
```

- **No escribe el catálogo.** Imprime un bloque `verification:` que se pega en la entrada, que a su vez pasa por Write + hook (ADR-0012).
- **Fuentes:** API REST de GitHub (actividad, licencia, calidad) + Scorecard **v5.7.0**. El binario de Scorecard se comprueba por **SHA-256 por plataforma** antes de ejecutarlo (D-031); cualquier otra versión o binario se rechaza.
- **Reproducibilidad:** `engines[]` registra `github-api` (versión de la API), `ossf-scorecard` (`v5.7.0`) y `trustfold-scorecard-map` (versión del mapeo). Con `commit_sha` + esas versiones, los hallazgos se reproducen.
- **Hallazgos (ADR-0013):** checks Critical/High con score < 10 y Medium/Low con score < 5; `-1` no es hallazgo. El `summary` copia literal el `reason` de Scorecard (en inglés); el español va en `verdict.notes`.

### Degradación

| Situación | Salida | Código |
|---|---|---|
| Todo bien | Bloque `completed` | 0 |
| Scorecard falla, se agota el tiempo, versión no fijada, check desconocido, posible token en la salida, o el commit cambia entre GitHub y Scorecard | Bloque `failed` con los hechos de GitHub y `security: null`, más aviso. Por R1 no puede respaldar un veredicto positivo | 1 |
| La API de GitHub falla, el repo no existe, host distinto de GitHub, rate limit insuficiente, sin token o binario incorrecto | **Ningún bloque**: la entrada conserva su verificación (`pending` si es nueva) | 2 |

### Rate limit (D-032)

- Cada verificación cuesta unas 77 llamadas REST (~70 de Scorecard y 7 de hechos).
- Antes de empezar, `verify` consulta `/rate_limit` (no consume cuota) y **se niega a arrancar con menos de 150 restantes**, indicando la hora de `reset`. Así se evita un `failed` a mitad de camino por agotar la cuota.
- **Sin caché ni modo por lotes en Fase 1** (deuda): con ~60 verificaciones por hora y token, la re-verificación de todo el catálogo (D-015) se reparte en ventanas de una hora. Una caché por (`repo`, `commit_sha`, versiones) evitaría repetir verificaciones de commits ya verificados.

## Veredicto humano: procedimiento mínimo

1. Leer la `promise` y reducirla a uno o dos criterios comprobables.
2. Probar la herramienta en un entorno aislado (proyecto desechable, contenedor o VM).
3. Elegir el `status` y escribir en `notes` qué se probó, con qué versión y qué pasó.
4. Si la evidencia está `pending` o `failed`, el veredicto solo puede ser `untested`, `not_fulfilled` o `rejected`.
