# ADR-0028 — Cierre de la Fase 3

- **Estado:** Aceptada, 2026-12-08. Decidido por: **director** (reinterpretación del criterio del punto 15 y cierre de la fase); redactado por el agente por delegación explícita limitada a esta sesión (ADR-0009).
- **Fecha:** 2026-12-08
- **Cumple:** el punto 3 del criterio de salida de [ADR-0024](0024-alcance-fase-3.md) ("la Fase 3 se cierra con un ADR que comprueba esos criterios").
- **Supera parcialmente:** [ADR-0024](0024-alcance-fase-3.md), solo en el criterio de salida del **punto 15** ("al menos una entrada nueva con una prueba reproducible del sandbox y un veredicto humano que pase el check de `decided_by`"). El resto de ADR-0024 sigue vigente.

## Contexto

La segunda mitad de la Fase 3 (plugin y más entradas) está en `main` (PR #18 a #21). Para el punto 15, ninguna de las entradas nuevas tiene prueba en el sandbox: el sandbox v1 ejecuta sin red y hoy solo prepara dependencias de npm (ADR-0021, `scripts/sandbox/stage1-npm.sh`). `context7` necesita red para cumplir su promesa, y el director considera que `playwright-mcp` y `mcp-reference-servers` tampoco encajan en el sandbox v1. Exigir el trial a la letra dejaría la fase abierta por una limitación de la herramienta de prueba, no del producto.

## Comprobación de los criterios de ADR-0024

| Criterio | Estado | Evidencia |
|---|---|---|
| Primera mitad: puntos 1–9, `decided_by` verificable y resumen en inglés en `main` con la CI en verde | **Cumplido** | PR #14 a #16 (ADR-0025, D-057 a D-067) |
| Punto 13, plugin: se instala desde este repositorio y, en un proyecto distinto, un agente obtiene la evidencia y el veredicto de una entrada | **Cumplido** | ADR-0027. El director lo instaló con `claude plugin marketplace add IanBertoni/TrustFold` + `claude plugin install trustfold@trustfold` y lo consultó en su sesión. Binarios `v0.1.0-alpha` publicados desde `main` (`1702752`), con hashes fijados en el plugin (PR #19) |
| Punto 15, más entradas | **Cumplido con el criterio de este ADR** | 3 entradas nuevas con evidencia (`playwright-mcp`, `context7`, `mcp-reference-servers`; D-069). `playwright-mcp` y `context7` con veredicto `partial` del director, que pasó el check obligatorio `verdict-author` (PR #20) |

Estado del catálogo al cerrar: **5 entradas**, todas con `verification.status: completed`, y **3 con veredicto humano**: `mcp-inspector` (`partial`, con 3 ejecuciones reproducibles del sandbox), `playwright-mcp` y `context7` (`partial`, por uso del director).

## Decisión

1. **El criterio del punto 15 queda así:** la prueba reproducible del sandbox se exige **solo cuando el sandbox puede ejecutar la herramienta** (red, sistema operativo y ecosistema que admita la versión vigente del sandbox). Para las que no puede ejecutar, la evidencia automática más un veredicto humano que pase `verdict-author` es el estándar.
2. **La Fase 3 queda cerrada** con el estado descrito arriba.
3. Un veredicto sin trial no se presenta como reproducible: sus `notes` son el único respaldo, y quien consulte el catálogo lo ve porque no cita ningún registro de `trials/`.

## Consecuencias

- Los veredictos de `playwright-mcp` y `context7` se apoyan en el uso del director, no en una ejecución reproducible. `mcp-inspector` sigue siendo la referencia de reproducibilidad.
- Cuando el sandbox admita red (Fase 4, ADR-0024) u otros ecosistemas, las herramientas que entonces pueda ejecutar vuelven a necesitar trial para un veredicto nuevo.
- Lo pendiente pasa a la Fase 4 o sigue como deuda: servidor MCP, overlay personal, captura desde vídeo, sandbox con red, especialista MCP (deuda 24) y la ambigüedad de `NOASSERTION` (deuda 28).

## Condición de supersesión

- Reabrir si un veredicto sin trial resulta engañoso en la práctica, o si el sandbox llega a ejecutar la mayoría de las herramientas del catálogo: entonces el trial vuelve a ser obligatorio para toda entrada nueva con veredicto.
