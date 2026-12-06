# ADR-0015 — Subcampos de evidencia: tablas con obligatoriedad explícita ("omitido = no evaluado") y versionado SemVer del contrato

- **Estado:** Aceptada, 2026-12-06. Aprobado por: agente, por **delegación explícita del director** limitada a esta sesión (ADR-0009).
- **Fecha:** 2026-12-06
- **Origen:** observación del `verifier` en D-035. **Cierra** el límite conocido de [ADR-0011](0011-coherencia-schema-validador.md) ("`verification.evidence` no se compara automáticamente").

## Contexto

`schema.md` describía `verification.evidence` con una tabla en prosa ("Subcampo | Contenido") **sin columna de obligatoriedad**:

- `license.osi_approved` y `quality.has_tests` aparecían sin decir si eran opcionales.
- `contributors_90d` aparecía como `int ≥ 0`, mientras el validador admite `null`.

El validador (JSON Schema) los trata como opcionales, y `verify` los omite a propósito porque desconocido no es `false` (D-031). No había contradicción explícita, pero sí un hueco: el contrato no decía nada y los tests de coherencia no podían cubrirlo.

## Criterios

Coherencia contrato/validador (ADR-0011); trazabilidad; ergonomía; coste de migración; coherencia con ADR-0003 (la evidencia no inventa datos).

## Opciones evaluadas

| Opción | Coherencia | Trazabilidad | Migración | ADR-0003 |
|---|---|---|---|---|
| 1. Declararlos opcionales en `schema.md` (solo texto) | Sí, pero sigue fuera de los tests | Media | Nula | Sí |
| 2. Hacerlos obligatorios con valores `unknown`/`not_available` | Requiere cambiar los tipos (bool → enum de tres estados) | Alta | **Rompe las 2 entradas** y sube versión mayor | Sí |
| 3. Eliminarlos | Sí | Se pierde información que puede ser útil | Rompe retrocompatibilidad | Sí |
| **4. Tablas estructuradas por subobjeto con "Oblig." explícito + principio "omitido = no evaluado" + tests de coherencia que las cubren** | **Sí, y comprobado automáticamente** | Alta | **Nula**: el conjunto de entradas válidas no cambia | Sí, de forma explícita |

## Decisión

**Opción 4.**

1. En `schema.md`, `verification.evidence` pasa a tener **una tabla por subobjeto** (`activity`, `license`, `security`, `findings[]`, `quality`) con el formato de anclas de ADR-0011 (campo en backticks, tipo, `sí`/`no`, reglas).
2. **Principio explícito:** dentro de un subobjeto evaluado, un campo **omitido significa "no evaluado"**. Nunca se escribe `false`, `0` ni un valor plausible para algo no observado (ADR-0003, D-031). Ejemplo: `has_tests` omitido no significa "sin tests".
3. Obligatoriedad: igual que el validador actual. En `security` son obligatorios `score`, `score_scale` y `engine`; en `findings[]`, `severity` y `summary`; el resto es opcional. `contributors_90d` es `int ≥ 0` o `null`.
4. Los **tests de coherencia** (`TestFieldTablesMatchSchema`, `TestEnumsMatchSchema`) cubren las nuevas tablas, incluido el enum de `severity` (que antes se leía de la prosa con una expresión regular).

## Versionado del contrato (precisión de la regla de `schema.md`)

La regla decía "cualquier cambio a este archivo requiere un ADR y subir `schema_version`". ADR-0011 ya editó `schema.md` (formato de anclas) sin subir versión, así que la regla literal ya no se aplicaba. Queda precisada con SemVer **sobre el conjunto de entradas válidas**:

- **Mayor/menor:** cambia qué entradas son válidas → ADR + subir versión + fixtures (principio 8).
- **Sin subida:** aclaraciones y cambios de formato que **no** cambian qué entradas son válidas → ADR igualmente, y prueba de que el resultado del validador no cambia (fixtures + catálogo).

Esta decisión es del segundo tipo: **`schema_version` sigue en 0.2.0**. El JSON Schema no cambia, y las 2 entradas y los 22 fixtures dan el mismo resultado.

## Consecuencias

- El límite conocido de ADR-0011 desaparece: toda la evidencia queda bajo los tests anclados.
- `verify` no cambia: ya cumplía el principio "omitido = no evaluado".
- Si algún día se quiere `has_tests`/`osi_approved` siempre presentes, sería un cambio de versión menor con un tipo de tres estados (opción 2), con su propio ADR.

## Condición de supersesión

Reabrir si un consumidor del catálogo necesita distinguir "no evaluado" de "no aplica" en estos campos.
