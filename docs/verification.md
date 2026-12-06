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

## Canalización (diseño; se implementa en Fase 1)

```
URL ──► normalizar y comprobar que existe ──► fijar commit_sha
     ──► motores de evidencia (lectura; código de terceros solo en sandbox)
     ──► informe del verifier (no escribe el catálogo)
     ──► revisión del curator contra CLAUDE.md
     ──► /add-tool escribe la entrada ──► hook valida el schema ──► commit con aprobación
```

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

- Fase 1: OpenSSF Scorecard (versión fijada) + API de GitHub para hechos.
- Fase 2: especialista MCP (`mcp-trust` como candidato principal, tras un spike).
- Los motores **no** corren en el hook pre-commit; solo bajo demanda (`/verify`).

Criterios para cualquier motor nuevo: licencia compatible con Apache-2.0; ejecutable sin enviar código a terceros; salida estructurada (JSON); versión identificable para `engines[].version`; que no ejecute el código analizado.

## Veredicto humano: procedimiento mínimo

1. Leer la `promise` y reducirla a uno o dos criterios comprobables.
2. Probar la herramienta en un entorno aislado (proyecto desechable, contenedor o VM).
3. Elegir el `status` y escribir en `notes` qué se probó, con qué versión y qué pasó.
4. Si la evidencia está `pending` o `failed`, el veredicto solo puede ser `untested`, `not_fulfilled` o `rejected`.
