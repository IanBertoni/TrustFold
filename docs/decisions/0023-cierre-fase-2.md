# ADR-0023 — Cierre de Fase 2; el especialista MCP pasa a Fase 3, condicionado a un candidato viable

- **Estado:** Aceptada, 2026-12-07. Aprobado por: agente, por **delegación explícita del director** limitada a esta sesión (ADR-0009).
- **Fecha:** 2026-12-07
- **Supera parcialmente:** [ADR-0017](0017-alcance-fase-2.md) y [ADR-0019](0019-especialista-mcp-tras-sandbox.md), **solo** en la fase del especialista MCP: sale de la Fase 2. Sus criterios de éxito para esa pieza siguen vigentes y se aplicarán cuando se retome. Aplica la condición de supersesión de ADR-0017: "si el director cumple el criterio de salida [...] decidir si [la pieza pendiente] sigue en Fase 2 o pasa a la siguiente".
- **Cumple:** el criterio de salida de [ADR-0014](0014-cierre-fase-1-sin-veredicto.md).

## Contexto

El criterio de salida de la Fase 2 (ADR-0014, ADR-0017) es **≥ 1 entrada con veredicto humano** distinto de `untested`, con `decided_by` real y `notes` que remiten a una prueba registrada en el sandbox. Estado el 2026-12-07:

| Pieza (orden de ADR-0019) | Estado | Evidencia |
|---|---|---|
| 1. CI | **Hecha** | D-044; `main` protegida con los checks de la CI (ADR-0018); deudas 3, 6 y 13 cerradas |
| 2. Sandbox | **Hecho** | ADR-0021; `trial.yml` + canarios (PR #6, #7, #8, #10). Dos ejecuciones de `mcp-inspector` reproducibles: mismos `sha256` en los pasos `compare: true` y 10/10 comprobaciones de aislamiento (runs 47847406167 y 47847648467; registros en `trials/mcp-inspector/`) |
| 3. Especialista MCP | **Sin candidato** | `mcp-trust` rechazado por falta de mantenimiento (D-046, ADR-0019). Deuda 24 |
| Criterio de salida | **Cumplido** | `mcp-inspector`: `partial`, `decided_by: IanBertoni`, `decided_at: 2026-12-07`, `notes` que citan los dos runs (PR #11, `0dc1b1a`). Lo decidió el director; el agente solo lo transcribió |

Sobre los criterios de la pieza 3 de ADR-0017:
- **Red:** pedía denegar la salida salvo una lista explícita; ADR-0021 eligió `--network none`, es decir, una lista vacía. Los canarios `network-tcp`, `network-dns` y `network-interfaces` lo comprueban en cada prueba, y la CI comprueba que un contenedor con red se detecta.
- **Disco:** solo son escribibles `/work` (directorio temporal del host) y `/tmp` (en memoria), con la raíz, `/src` y `/trial` de solo lectura; el contenedor y la VM se destruyen al terminar.
- **Reproducibilidad:** mismos códigos de salida y salidas registradas.

El especialista MCP no tiene candidato, y no hay ninguna fecha observable en la que vaya a tenerlo. Mantener la Fase 2 abierta solo por esa pieza dejaría la fase sin final medible.

## Decisión

1. **La Fase 2 queda cerrada** el 2026-12-07: el criterio de salida se cumple, y las piezas 1 y 2 cumplen sus criterios.
2. **El especialista MCP (pieza 2 de ADR-0017, pieza 3 en el orden de ADR-0019) pasa a la Fase 3, condicionado:** solo entra en el alcance de la Fase 3 si un spike encuentra un candidato viable con los criterios de ADR-0017 (licencia compatible, salida estable en 2 ejecuciones, ninguna ejecución del código analizado) y con mantenimiento comprobado (lección de D-046). Si no hay candidato, la deuda 24 sigue abierta con su mitigación actual (la advertencia del `verifier` para `kind: mcp-server`). Este ADR **no** fija el alcance de la Fase 3.
3. **Criterio de entrada de la Fase 3.** La Fase 3 empieza cuando se cumplen las tres condiciones:
   1. Este ADR está aceptado, y `progress.md` y `docs/architecture.md` muestran la Fase 2 cerrada.
   2. Hay un **análisis de brecha** escrito: el estado frente a la misión (ADR-0001), las deudas abiertas, los límites de v1 del sandbox (solo Linux y Node, sin red en la etapa 2, sin pasos interactivos) y las piezas aplazadas (plugin y servidor MCP, ADR-0004; especialista MCP). El director lo ha leído.
   3. El director aprueba un **ADR de alcance de Fase 3** (Nivel A), con piezas, orden y criterios medibles por pieza, como ADR-0017 hizo para la Fase 2. Hasta entonces no se implementa nada de la Fase 3.

## Deudas

- **Se cierra con este ADR:** la **20** (veredicto humano pendiente), que ya está cerrada en `progress.md` por el PR #11. Este ADR la registra como el criterio de salida cumplido.
- **Ya cerradas durante la Fase 2** (se citan para dejar el registro completo): 3, 6, 12 (para el catálogo), 13, 23, 25 y 26.
- **Se reclasifica:** la **24** (sin análisis específico de MCP) pasa a la Fase 3, condicionada a un candidato.
- **Siguen abiertas, sin fase asignada** (entran en el análisis de brecha):
  - 4: patrones de secretos sin reglas `deny`.
  - 5: `gh` y `go` fuera del PATH de la sesión.
  - 7: primera ejecución de un binario nuevo ≈ 0,7 s; aceptada.
  - 14: rate limit de `verify`, sin caché ni lotes.
  - 16: se omiten `has_tests` y `osi_approved`.
  - 27: runners de macOS sin asignar; excepción documentada.
- **Previstas por ADR-0017, sin número todavía:**
  - Mantenimiento manual de las acciones fijadas por SHA.
  - Coste de mantener la imagen del sandbox: la imagen de Node está fijada por digest y hay que actualizarla a mano.

## Consecuencias

- La Fase 2 deja un sandbox probado y un primer veredicto. El catálogo tiene 2 entradas: una con veredicto `partial` y otra (`github-mcp-server`) que no se puede probar en el sandbox v1 porque necesita red.
- El veredicto `partial` cubre solo el cliente CLI de `mcp-inspector`. La interfaz web y la de terminal siguen sin evaluar: es una brecha conocida, no un fallo.
- `docs/architecture.md` y `progress.md` se actualizan para mostrar la Fase 2 cerrada.

## Condición de supersesión

- Reabrir si se descubre que el veredicto de `mcp-inspector` no se apoya en lo que dice el registro: por ejemplo, si los registros no validan o los runs citados no corresponden.
- El ADR de alcance de Fase 3 puede incluir o excluir el especialista MCP; si cambia la condición del punto 2, debe citar este ADR.
