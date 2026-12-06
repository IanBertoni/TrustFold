# ADR-0009 — Niveles de decisión (A/B/C) y protocolo de gobernanza

- **Estado:** Aceptada, 2026-12-06. Aprobado por: agente, por **delegación explícita del director** en la sesión del 2026-12-06 (resolución de las enmiendas E1–E6 del dry-run de gobernanza).
- **Fecha:** 2026-12-06
- **Relacionados:** [`docs/governance.md`](../governance.md) (protocolo operativo), [`decisions/derivations.md`](derivations.md) (registro)

## Contexto

El dry-run de gobernanza (2026-12-06) aplicó un protocolo de derivación a 7 preguntas y encontró que el framework **no define qué decisión merece un ADR**. El principio 5 de `CLAUDE.md` ("ADR antes que código") leído al pie de la letra convierte cada biblioteca en un ADR que el director debe aprobar. Ignorarlo deja decisiones sin rastro. Los dos extremos son malos.

## Decisión

Toda decisión pertenece a uno de tres niveles. **En caso de duda entre dos niveles, se aplica el más alto.**

### Nivel A: ADR + aprobación del director

- Misión, no-goals y principios de `CLAUDE.md`.
- Licencias (código y datos).
- Alcance de fase y sus criterios de éxito.
- Promesa pública: README, About, topics.
- Contrato de datos: `docs/schema.md` y su `schema_version`.
- Motores de evidencia (elección, alta o baja).
- Cualquier **requisito nuevo para el usuario final** (runtime, binario externo, token, permiso).
- Cambios en `.claude/settings.json` que **relajen** permisos, deny o hooks. Endurecerlos es Nivel B.
- Aprobación y supersesión de ADRs.
- Trade-offs de apertura o monetización.

### Nivel B: el agente decide y registra

Elecciones **dentro de un stack ya aprobado por un ADR** que cumplen los criterios que ese ADR, `schema.md` o `governance.md` fijan:

- bibliotecas y dependencias directas (con registro en [`docs/dependencies.md`](../dependencies.md));
- estructura de tests, fixtures y organización interna del código;
- endurecimiento de permisos o hooks;
- mediciones informativas adicionales.

Requisitos: la decisión se registra en [`derivations.md`](derivations.md) **antes** de actuar, cita sus fuentes y es **reversible sin supersesión** (otra entrada de nivel B puede reemplazarla, citando la anterior).

### Nivel C: libre, sin registro

Nombres internos, refactors sin cambio de comportamiento, formato y redacción de docs que no cambie su significado.

## Delegación

El director puede **delegar explícitamente** una decisión de Nivel A en una sesión concreta. La decisión delegada:

- se registra con la marca "aprobada por delegación explícita del director, <fecha>";
- sigue siendo Nivel A: si requiere ADR, el ADR se escribe;
- no crea una delegación permanente. La siguiente decisión de Nivel A vuelve a requerir al director.

## Consecuencias

- La mayoría de las decisiones de implementación de Fase 1 son Nivel B. El director solo ve las de Nivel A.
- [`docs/governance.md`](../governance.md) contiene el protocolo operativo: fuentes, precedencia, clasificación y registro.
- El principio 5 de `CLAUDE.md` se lee como "ADR antes que código **para decisiones de Nivel A**".

## Alternativas descartadas

- **Todo a ADR:** convierte al director en cuello de botella para decisiones reversibles y baratas.
- **Criterio libre del agente:** sin registro, las decisiones de Nivel B se pierden y la siguiente sesión puede contradecirlas sin saberlo.
- **Umbral por coste (horas o líneas):** no es medible antes de actuar y no captura lo que importa, que es la irreversibilidad y el impacto externo.

## Condición de supersesión

Reabrir si, en una fase, ≥ 2 decisiones de Nivel B tienen que revertirse porque debieron ser Nivel A, o si el director juzga que el volumen de Nivel A sigue siendo un cuello de botella.
