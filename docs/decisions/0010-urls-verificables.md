# ADR-0010 — URLs verificables en el contrato (`schema_version` 0.2.0)

- **Estado:** Aceptada, 2026-12-06. Aprobado por: agente, por **delegación explícita del director** limitada a esta sesión (ADR-0009).
- **Fecha:** 2026-12-06
- **Origen:** hallazgo 2 del trial (`spikes/go-jsonschema/RESULTS.md`); D-019.
- **Supera:** ningún ADR (ninguno regulaba las URLs). Cambia `docs/schema.md` de 0.1.0 a 0.2.0.

## Contexto

- `schema.md` 0.1.0 solo exigía que `repo_url` empezara por `https://` y que la URL "existiera y hubiera sido comprobada", algo que un validador offline **no puede comprobar**.
- El hook de prompt de Fase 0 prohibía además "marcadores (`<owner>`, `example.com`, etc.)", una regla que **no estaba en el contrato**.
- El ejemplo de `schema.md` usaba `https://github.com/<owner>/<repo>` y validaba. Contrato y hook estaban en desacuerdo, y la precedencia de `governance.md` §1 da la razón al contrato.

## Criterios

1. Coherencia contrato/hook (un solo texto normativo).
2. Verificabilidad de las entradas reales.
3. Coste de migración (hoy: **0 entradas** en `catalog/`; 1 ejemplo en `schema.md`; 19 fixtures del trial).
4. Ergonomía para quien contribuye (mensajes claros, sin sorpresas).

## Opciones evaluadas

| Opción | Coherencia | Verificabilidad | Migración | Ergonomía |
|---|---|---|---|---|
| **1. Endurecer `schema.md`** con la prohibición tal como la redactó el hook ("marcadores, example.com, etc.") | Alta, pero "etc." no es comprobable: el hook seguiría interpretando | Media | Baja | Media: reglas difusas dan errores imprevisibles |
| **2. Relajar el hook** | Alta | **Baja**: una entrada con `<owner>` pasaría al catálogo | Nula | Alta, pero a costa de la confianza |
| **3. Distinguir contexto** (marcadores permitidos solo en el ejemplo) | Baja: dos contratos | Alta en `catalog/` | Media: el validador necesita un modo "ejemplo" | Baja; además rompe el principio 8 ("el ejemplo siempre valida" con las mismas reglas) |
| **4. Endurecer con una definición cerrada y comprobable ("URL verificable")** + ejemplo con URL real + hook que cita la regla | **Alta**: el hook resume una regla escrita, sin "etc." | **Alta en sintaxis**. La existencia la comprueba la canalización de verificación, no el validador | Baja: 1 ejemplo + subir la versión en fixtures | Alta: el error dice qué parte de la URL falla |

## Decisión

**Opción 4.** Nueva regla de tipo **U1 (URL verificable)** en `schema.md`, aplicable a `repo_url` y `source.url`:

1. Esquema `https://`.
2. Host en minúsculas, solo `[a-z0-9.-]`, puerto opcional. Sin usuario ni contraseña: la URL canónica no lleva credenciales.
3. Sin espacios ni los caracteres `<`, `>`, `{`, `}` en ninguna parte (marcadores de plantilla).
4. Host que no sea un nombre reservado para ejemplos o pruebas (RFC 2606 / RFC 6761): `example.com`, `example.net`, `example.org` y sus subdominios, los TLD `.example`, `.test`, `.invalid` y `.localhost`, y `localhost`.

**Separación de responsabilidades:**

- **El validador** (offline, en pre-commit) garantiza que la URL **no es un marcador**.
- **La canalización de verificación** (`verifier`, paso 2 de `verification-procedure`) garantiza que **existe**.

La frase de 0.1.0 "debe existir y haber sido comprobada" pasa a la sección de proceso, no a la de validación.

El ejemplo de `schema.md` usa la URL real de este repositorio y describe a TrustFold, para que el ejemplo sea coherente y no mezcle datos.

## Consecuencias

- `schema_version` pasa a **0.2.0**, y el `const` del schema del trial, los fixtures y el generador sintético se actualizan.
- Fixtures nuevos (principio 8): marcadores en `repo_url`, dominio reservado y marcador en `source.url`.
- El hook de `.claude/settings.json` se reescribe para citar U1 literalmente, sin "etc.". El hook se **endurece**, así que es Nivel B según ADR-0009, pero va en este mismo cambio por coherencia.
- El validador de producción implementa U1 dentro del JSON Schema (`pattern` + `not`), sin código adicional.
- Limitación conocida: U1 no detecta URLs bien formadas pero inventadas (p. ej. un repo que no existe). Eso es trabajo de la verificación (ADR-0003, ADR-0008), y sigue prohibido por `CLAUDE.md`.

## Condición de supersesión

Reabrir si aparece una herramienta legítima alojada fuera de `https` o en un host que U1 rechace, o si los falsos positivos de U1 bloquean ≥ 2 contribuciones reales.
