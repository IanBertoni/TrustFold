---
name: verification-procedure
description: Procedimiento estándar de TrustFold para reunir evidencia automática sobre un repositorio (actividad, licencia, seguridad, calidad) y volcarla en el bloque `verification` del schema. Úsala al verificar cualquier URL de herramienta para agentes (MCP, plugin, skill).
---

# Procedimiento de verificación (Fase 1: `trustfold verify`)

Contrato de salida: bloque `verification` de `docs/schema.md`. Modelo y degradación: `docs/verification.md`. Mapeo: ADR-0013.

## Pasos

1. **Normalizar la URL.** Quita fragmentos, `/tree/...` y parámetros. Si no es un repositorio (es un vídeo, una landing), detente y pide la URL del repositorio a la persona. No la busques ni la deduzcas.
2. **Producir la evidencia con el binario**, nunca a mano: el agente principal ejecuta `bin/trustfold verify <url>` (Bash). Ese comando consulta la API de GitHub y Scorecard v5.7.0 (binario comprobado por hash) y **no escribe** nada.
3. **Revisar el bloque** (el `verifier` puede hacerlo, en solo lectura):
   - `completed`: comprobar que `commit_sha` es de 40 hex, que `engines` incluye `github-api`, `ossf-scorecard` y `trustfold-scorecard-map`, y leer los hallazgos por severidad.
   - `failed` (código 1): se usa tal cual; no puede respaldar un veredicto positivo (R1).
   - Sin bloque (código 2): la entrada queda o sigue en `pending`; se informa de la causa.
4. **Señales para la persona**, sin convertirlas en veredicto: repo archivado, licencia `NOASSERTION`, hallazgos `critical`/`high`, servidor MCP sin análisis específico de MCP (ADR-0008, Fase 2).

## Prohibido

- Escribir o corregir a mano cualquier campo de `verification` (score, hallazgos, fechas, SHA).
- Ejecutar código del repositorio, clonarlo para ejecutarlo o instalar sus dependencias.
- Traducir o reescribir los `summary` de Scorecard: el español va en `verdict.notes` (ADR-0013).
- Opinar sobre si cumple su promesa.
