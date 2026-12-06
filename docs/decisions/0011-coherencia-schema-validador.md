# ADR-0011 — Coherencia entre `schema.md` y el validador: tests anclados en lugar de generación

- **Estado:** Aceptada, 2026-12-06. Aprobado por: agente, por **delegación explícita del director** limitada a esta sesión (ADR-0009).
- **Fecha:** 2026-12-06
- **Ampliada por [ADR-0015](0015-evidencia-subcampos-opcionales.md):** el "límite conocido" sobre `verification.evidence` queda cerrado (tablas con anclas y tests).
- **Supera parcialmente:** [ADR-0006](0006-lenguaje-de-implementacion.md), solo la frase "JSON Schema **generado** desde `schema.md`" (Decisión y premisas). El resto de ADR-0006 (Go, bibliotecas, criterios del trial) sigue vigente.

## Contexto

ADR-0006 pide que el JSON Schema se **genere** desde `docs/schema.md`. Su propósito declarado es que contrato y validador **no diverjan** ("si discrepan, el validador es un bug").

`schema.md` es prosa con tablas. Las reglas cruzadas (R1–R6), el tipo U1 y las condiciones `null sii…` están en lenguaje natural. Un generador tendría que interpretar prosa, y eso no es determinista. Según [`governance.md` §3](../governance.md), cuando la letra de un ADR no sirve a su propósito, resolverlo es Nivel A. El director lo delegó en esta sesión.

## Criterios

1. Cumple el propósito: no divergencia.
2. Robustez ante cambios de formato de `schema.md`. Un cambio de formato tiene que **fallar de forma ruidosa**, nunca silenciosa.
3. Coste de mantenimiento.
4. Trazabilidad para quien cambia una regla.
5. Compatibilidad con la regla de supersesión.

## Opciones evaluadas

| Opción | Propósito | Robustez | Mantenimiento | Trazabilidad | Supersesión |
|---|---|---|---|---|---|
| **1. Generador desde Markdown** | Solo en lo tabular; la prosa (R1–R6, U1) no es generable | **Baja**: un cambio de redacción rompe el generador o, peor, genera algo distinto en silencio | Alto: parser propio | Media | Cumple la letra |
| **2. JSON Schema a mano + tests** (ejemplo extraído, fixture por regla en una lista fija) | Parcial: una regla **nueva** en el documento no se detecta si nadie actualiza la lista del test | Alta | Bajo | Media | Requiere supersesión parcial |
| **3. Híbrido con tabla estructurada aparte** (p. ej. `rules.yaml` referenciado desde `schema.md`) | Alto entre tabla y validador | Alta | Medio | Media | Supersesión parcial |
| **4. JSON Schema a mano + tests de coherencia anclados en `schema.md`** | **Alto**: cada elemento normativo con ancla se compara automáticamente | **Alta**: si un ancla desaparece, el test falla diciendo qué ancla falta | Bajo | **Alta**: cambiar una regla en el documento hace fallar un test que nombra la regla | Supersesión parcial |

La opción 3 crea un **tercer artefacto** (documento, tabla, schema) y por tanto dos fronteras de divergencia en lugar de una: la tabla no sustituye a la prosa, así que el documento puede seguir diciendo otra cosa.

## Decisión

**Opción 4.** El JSON Schema (`internal/catalog/catalog.schema.json`) se mantiene a mano y es la fuente operativa. `schema.md` sigue siendo el contrato normativo. Su coherencia la garantizan **tests anclados** que leen `schema.md` sin interpretar prosa:

| Ancla en `schema.md` | Test |
|---|---|
| `**Versión del schema:** \`X\`` | `X` = `const` de `schema_version` en el JSON Schema |
| Bloque ` ```yaml ` bajo `## Ejemplo` | El ejemplo valida, con el nombre de archivo derivado de su `id` |
| `N. **Rk:**` (reglas cruzadas) y `### Uk:` (tipos) | Cada id `rk`/`uk` tiene al menos un fixture inválido `testdata/invalid/<id>-*.yaml` |
| Filas `\| \`campo\` \|` de las tablas Raíz, `source`, `verification` y `verdict` | El conjunto de campos = `properties` del objeto, y los marcados `sí` = `required` |
| Lista de valores con backticks en la última celda de los campos enum (y `severity: a\|b\|…`) | El conjunto = `enum` del JSON Schema |

Cada test **falla si no encuentra su ancla** y nombra la que falta. Así, un cambio de formato del documento nunca pasa en silencio.

## Formato obligatorio de `schema.md` (se deriva de esta decisión)

- Reglas cruzadas como `N. **Rk:** …`; tipos como `### Uk: …`.
- Tablas de campos con el campo en backticks en la primera celda y `sí`/`no` en la tercera.
- Valores de enum en backticks en la última celda.

Cambiar este formato exige actualizar los tests en el mismo commit. El test fallará si no se hace.

## Consecuencias

- `schema.md` sustituye "se genera a partir de aquí" por "se mantiene en coherencia mediante los tests de ADR-0011".
- Los fixtures inválidos de las reglas con id se nombran por su id (`u1-…`, `r1-…`). Los que no tienen id (enum, campos adicionales, YAML) siguen en una lista fija del test.
- **Límite conocido:** el contenido de `verification.evidence` (tabla "Subcampo | Contenido" en prosa) y las restricciones numéricas (longitudes, `maxItems`) **no** se comparan automáticamente. Ahí la coherencia depende de los fixtures (principio 8). Si se convierten a tabla con anclas, se incorporan al test.

## Condición de supersesión

Reabrir si un cambio real de `schema.md` diverge del validador sin que ningún test falle, o si `schema.md` pasa a un formato estructurado (p. ej. JSON Schema como fuente con documentación generada), en cuyo caso la generación inversa sería viable.
