# ADR-0026 — macOS en la CI: de obligatorio a informativo

- **Estado:** Aceptada, 2026-12-08. Decidido por: **director**; redactado por el agente por delegación explícita limitada a esta sesión (ADR-0009).
- **Fecha:** 2026-12-08
- **Origen:** deuda 27 (`progress.md`).
- **Supera parcialmente:** [ADR-0018](0018-repositorio-publico.md), solo en que `test (macos-latest)` sea un check obligatorio de `main`; y [ADR-0024](0024-alcance-fase-3.md), solo en la decisión 6 ("macOS sigue siendo obligatorio"), el criterio del punto 7 ("el check sigue siendo obligatorio") y la excepción de macOS del criterio de salida de la primera mitad. El resto de ambos ADRs sigue vigente.

## Contexto

- Los runners de macOS del plan gratuito se quedan en cola y se cancelan sin ejecutar ningún paso, de forma intermitente: af0a9aa, 871b3be (dos veces), el run de la mutación del PR #10, fbd8691, el PR #11, 0dc1b1a, el PR #12 y def7d65 (deuda 27). No es un fallo del código: el mismo contenido pasa macOS al relanzarlo.
- La mitigación de ADR-0024 (`rerun-macos.yml`, hasta 2 reintentos, y `timeout-minutes: 20`, D-062) reduce el problema, pero no lo elimina: si GitHub no asigna runner, un check obligatorio bloquea el merge de un PR correcto, y `enforce_admins` impide saltárselo.
- Linux y Windows cubren las dos familias de rutas y de shell que el validador y los hooks tratan de forma distinta. macOS comparte con Linux el comportamiento POSIX.

## Decisión

1. `test (macos-latest)` **deja de ser un check obligatorio** de la protección de `main`. Se aplica con `gh api` sobre `required_status_checks`.
2. **El job sigue en `ci.yml`** y se ejecuta en cada push y PR, como información. `rerun-macos.yml` y el timeout se mantienen.
3. Los demás checks obligatorios no cambian (`test (ubuntu-latest)`, `test (windows-latest)`, `strict`, `enforce_admins`), y se añade `verdict-author` (ADR-0025, decisión 3).

## Consecuencias

- Un PR puede mergearse con macOS cancelado o en cola. La regresión exclusiva de macOS deja de estar garantizada por la protección y depende de revisar el resultado del job.
- La deuda 27 se cierra: el problema de infraestructura ya no bloquea `main`.

## Condición de supersesión

- Si los runners de macOS se estabilizan o el repositorio pasa a un plan de pago (GitHub Pro o superior), macOS **vuelve a ser obligatorio** con un ADR que supere este.
