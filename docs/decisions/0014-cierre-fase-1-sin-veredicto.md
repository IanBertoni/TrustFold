# ADR-0014 — Fase 1 se cierra con entradas con evidencia; el primer veredicto humano es un criterio diferido con canal propio

- **Estado:** Aceptada, 2026-12-06. Aprobado por: agente, por **delegación explícita del director** limitada a esta sesión (ADR-0009).
- **Fecha:** 2026-12-06
- **Reinterpreta:** el entregable 4 del alcance de Fase 1 (D-008: "tres entradas reales vía `/add-tool`, con veredicto humano en al menos una"). No toca `CLAUDE.md`: el principio 1 y las prohibiciones sobre veredictos quedan intactos.

## Contexto

- `CLAUDE.md`: un agente nunca pone un veredicto distinto de `untested`, ni en nombre de una persona.
- El director no va a ejecutar código de terceros, y el entorno del agente no tiene sandbox.
- Hay 2 entradas reales con evidencia `completed` (D-035). El criterio "al menos una con veredicto humano" no puede cumplirse en Fase 1 sin romper un principio o sin un juicio del director que hoy no existe.

## Criterios

Respeto a `CLAUDE.md`; viabilidad sin que el director ejecute código; trazabilidad del veredicto; coste de mantenimiento; cumplir el alcance o justificar el aplazamiento.

## Opciones evaluadas

| Opción | `CLAUDE.md` | Viable sin ejecutar código | Trazabilidad | Coste | Alcance |
|---|---|---|---|---|---|
| 1. Cerrar con 2 entradas y diferir la tercera a Fase 2 (harness de sandbox) | Respeta | Sí | n/a (no hay veredicto) | Bajo | Aplazado con justificación |
| 2. Veredicto delegado al agente con sandbox mínimo y auditoría | **Rompe el principio 1** | **No**: este entorno no tiene sandbox, y un sandbox improvisado ejecutaría código de terceros sin garantías | Media | Alto | Cumple en apariencia |
| 3. Veredicto del director sobre una herramienta que ya usa, atribuido (`decided_by: IanBertoni`) | Respeta | Sí | Alta si la justificación es suya | Bajo | Cumple, **pero necesita la elección y las palabras del director**: el agente no puede inventarlas |
| **4. 1 + 3: cerrar con las entradas con evidencia y dejar abierto un canal de veredicto por uso real, sin ejecutar código** | Respeta | Sí | Alta | Bajo | Reinterpretado explícitamente aquí |

**La opción 2 se descarta:** no es viable sin comprometer la seguridad (lo exige el brief) y rompe el principio fundacional del proyecto (ADR-0003).

## Decisión

**Opción 4.**

1. **Entregable 4 de Fase 1, reinterpretado:** "**al menos 2 entradas reales** con evidencia `completed` vía `/add-tool` (cumplido, D-035), más el **canal de veredicto documentado**". El criterio "≥ 1 entrada con veredicto humano" pasa a **criterio de salida de la Fase 2** (o antes, si el director usa el canal).
2. **Canal de veredicto por uso real** (no requiere ejecutar nada nuevo):
   - El director dice, con sus palabras, qué herramienta usa, desde cuándo y para qué, y si cumple la promesa del catálogo.
   - El agente transcribe **literalmente** esa justificación en `verdict.notes`, con `decided_by: IanBertoni` y la fecha. Si la herramienta no está en el catálogo, primero pasa por `/add-tool`.
   - **R1 sigue mandando:** `fulfilled` o `partial` exigen evidencia `completed`.
   - Un veredicto `rejected` también es válido sin probar la herramienta, por ejemplo por licencia o por un hallazgo de seguridad (`schema.md`), pero lo decide la persona, nunca el agente.
   - Queda documentado en `CONTRIBUTING.md` ("Human verdicts").
3. **Lista corta para el director** (sin compromiso): herramientas que este proyecto ya usa y que él ha tenido que manejar: `cli/cli` (GitHub CLI, instalada y autenticada durante el proyecto), `github/github-mcp-server` (ya en el catálogo) y `modelcontextprotocol/inspector` (ya en el catálogo). El agente **no** presupone que las use: solo las propone.
4. La Fase 2 incluye un **harness de sandbox** (contenedor o VM desechable, sin red saliente salvo la necesaria) como prerrequisito para que el veredicto se apoye en pruebas reproducibles.

## Consecuencias

- La Fase 1 puede cerrarse sin relajar ningún principio. El aplazamiento queda escrito, con la razón y con un canal para adelantarlo.
- Ninguna entrada puede ser `fulfilled` hasta que una persona lo diga (deuda visible en `progress.md`).
- `CLAUDE.md` no cambia.

## Condición de supersesión

Reabrir cuando exista el harness de sandbox (Fase 2), o si el director decide que el veredicto por uso real no basta y exige pruebas reproducibles para todo `fulfilled`.
