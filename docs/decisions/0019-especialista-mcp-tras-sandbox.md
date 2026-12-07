# ADR-0019 — `mcp-trust` rechazado; el especialista MCP pasa detrás del sandbox

- **Estado:** Aceptada, 2026-12-07. Aprobado por: agente, por **delegación explícita del director** limitada a esta sesión (ADR-0009). **Superada en parte** por [ADR-0023](0023-cierre-fase-2.md) (2026-12-07): el especialista MCP sale de la Fase 2 y pasa a la Fase 3, condicionado a un candidato viable.
- **Fecha:** 2026-12-07
- **Supera parcialmente:** [ADR-0017](0017-alcance-fase-2.md), solo en el **orden** de las piezas 2 y 3 y en el candidato de la pieza 2. Los criterios de éxito, el fuera de alcance y el resto de ADR-0017 siguen vigentes. Aplica su condición de supersesión: "si el spike del especialista MCP falla y no hay alternativa, la pieza 2 se sustituye o se aplaza con un ADR que cite este".
- **Afecta a:** [ADR-0008](0008-motores-de-evidencia.md) (`mcp-trust` como candidato principal).

## Contexto

El spike ([RESULTS.md](../../spikes/mcp-trust/RESULTS.md)) concluye:

- **Licencia:** Apache-2.0. Pasa.
- **No ejecución:** pasa por revisión de código. El análisis es estático por defecto, y la introspección (que arranca el servidor) solo se activa con `--introspect`, y para objetivos reales solo con `--sandbox docker`.
- **Mantenimiento: falla la política de dependencias.** 18 commits en una sola jornada (2026-07-08), un autor, 5 meses sin actividad, 1 estrella, paquete `private` sin publicar y releases sin binarios.
- **Salida estable y mapeo:** no evaluados. Habría que instalar su árbol de npm fuera de un sandbox, para una herramienta que ya falla la política.

No hay alternativa evaluada: ADR-0008 solo analizó `mcp-trust` como especialista MCP. Construir un escáner propio es un **no-goal** (`CLAUDE.md`: "no es un escáner de seguridad propio").

## Opciones evaluadas

| Opción | Respeta la política | Respeta los no-goals | Riesgo | Avance de Fase 2 |
|---|---|---|---|---|
| A. Integrar `mcp-trust` igualmente, con su versión fijada por SHA | **No** (sin mantenimiento) | Sí | Instalar un árbol de npm sin revisar, y un motor huérfano que fija la versión de mapeo (D-015) | Rápido en apariencia |
| B. Bifurcar (*fork*) `mcp-trust` y mantenerlo | Sí, en teoría | **No en la práctica**: pasaría a ser un escáner propio | Coste alto y permanente | Lento |
| **C. Rechazar `mcp-trust`; el sandbox pasa a ser la pieza 2 y el especialista MCP la 3, con un spike de alternativas** | Sí | Sí | Bajo | El sandbox no depende del especialista |
| D. Quitar el especialista MCP de la Fase 2 | Sí | Sí | El hueco "sin análisis específico de MCP" sigue abierto | Más rápido, pero renuncia a una pieza aceptada sin haber buscado alternativas |

## Decisión

**Opción C.**

1. `mcp-trust` queda **rechazado como dependencia** y registrado como tal en `docs/dependencies.md`. Si recupera mantenimiento (actividad sostenida y releases publicadas), puede volver a evaluarse.
2. **Nuevo orden de la Fase 2:** CI (hecha) → **sandbox** → **especialista MCP**.
3. **Spike de alternativas para el especialista**, con los mismos 5 puntos más el de mantenimiento **explícito antes de instalar nada**: actividad en los últimos 90 días, más de un contribuidor o una organización detrás, y distribución publicada con versión. Un candidato que haya que instalar sin binario verificable por checksum se prueba **dentro del sandbox** (pieza 2), no en la máquina del director. El primer paso es buscar candidatos; no se presupone ninguno.
4. Hasta entonces sigue vigente la mitigación de ADR-0008: advertencia "sin análisis específico de MCP" en el informe del `verifier` para `kind: mcp-server`.

### Por qué el sandbox va ahora antes

- El matiz de ADR-0017 contemplaba este cambio de orden solo si `mcp-trust` ejecutaba código. Aquí el motivo es otro (el mantenimiento), pero la consecuencia práctica es la misma: **el especialista no puede avanzar sin un entorno aislado**, ni para evaluar alternativas instalables ni para la introspección, que es lo que da la mejor evidencia MCP.
- El sandbox habilita además el criterio de salida de Fase 2 (ADR-0014).

## Consecuencias

- La deuda "sin análisis específico de MCP" sigue abierta y pasa detrás del sandbox.
- ADR-0017: se actualiza solo su línea de estado para enlazar este ADR.
- ADR-0008: su "candidato principal" queda sin efecto. No se reescribe; este ADR lo supera en ese punto.

## Condición de supersesión

Reabrir si aparece un especialista MCP mantenido que se pueda verificar sin instalarlo fuera del sandbox (por ejemplo, un binario con checksum, como Scorecard): en ese caso puede volver delante del sandbox.
