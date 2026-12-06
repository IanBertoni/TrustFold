# ADR-0003 — Modelo de verificación: evidencia automática separada del veredicto humano

- **Estado:** Aceptada
- **Fecha:** 2026-12-06

## Contexto

"¿Es buena esta herramienta?" mezcla dos preguntas: (a) si el repositorio está sano y es seguro, que puede medirse, y (b) si hace lo que prometía el vídeo o post que lo dio a conocer, que exige probarlo y juzgar. Si se mezclan, un trust score alto parece un "sí, úsala", y un juicio humano parece objetivo.

## Decisión

1. Cada entrada tiene dos bloques independientes en el schema: `verification`, que solo producen herramientas, y `verdict`, que solo produce una persona.
2. **La evidencia nunca escribe el veredicto.** Ningún motor, hook o agente puede poner `verdict.status` en `fulfilled` o `partial`.
3. **No hay veredicto positivo sin evidencia.** `fulfilled` y `partial` exigen `verification.status = completed` y una nota que explique el juicio.
4. **Quien verifica no escribe el catálogo.** El subagente `verifier` es de solo lectura y entrega un informe. La escritura la hace el agente principal tras revisión, vía `/add-tool`.
5. **Los motores son intercambiables.** TrustFold no implementa escaneo propio. Cada evidencia registra qué motor y qué versión la produjo y sobre qué commit. En Fase 1 se evalúan candidatos existentes (ver `docs/verification.md`).

## Consecuencias

- El schema incluye `engine`, `engine_version` y `commit_sha` en la verificación: la evidencia es reproducible y caduca.
- Un trust score externo se guarda tal cual, con su escala y su motor; TrustFold no lo reinterpreta ni lo agrega en Fase 0.
- El veredicto puede quedarse en `untested` indefinidamente; eso es honesto, no una deuda.
