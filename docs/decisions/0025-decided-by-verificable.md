# ADR-0025 — `decided_by` verificable: la CI exige que el autor del PR sea quien decide

- **Estado:** Aceptada, 2026-12-07. Decidido por: **director** (decisión 4 de [ADR-0024](0024-alcance-fase-3.md)); diseño redactado por el agente por delegación explícita limitada a esta sesión (ADR-0009).
- **Fecha:** 2026-12-07
- **Desarrolla:** [ADR-0003](0003-modelo-de-verificacion.md) (evidencia ≠ veredicto) y [ADR-0014](0014-cierre-fase-1-sin-veredicto.md) (veredicto humano con `decided_by` real).
- **Supera parcialmente:** [ADR-0017](0017-alcance-fase-2.md), solo en el criterio de la CI "solo los disparadores `push` y `pull_request` (nunca `pull_request_target`)" y **solo para `verdict-author.yml`**. El riesgo que ese criterio evita es ejecutar código de un PR con los privilegios del repositorio base. Este workflow no lo hace: compila y ejecuta solo código del commit base, lee el PR como datos, no usa secretos y tiene `contents: read`. Con `pull_request`, en cambio, el PR podría falsificar el check (D-067). El resto de la CI sigue con `push` y `pull_request`.
- **No cambia el contrato:** `schema.md` sigue en 0.3.0. El conjunto de entradas válidas no cambia, porque la regla compara dos versiones del catálogo con el autor de un PR, y eso no es una propiedad de una entrada.

## Contexto

`verdict.decided_by` es texto libre: el validador solo comprueba que no esté vacío (R2). Cualquiera puede abrir un PR con un veredicto firmado con el nombre de otra persona, y nada lo detecta. Para una capa de confianza, "firmar" sin comprobar la firma no es serio (análisis de brecha, S6).

Todo cambio a `main` pasa por un PR con la CI en verde, también para administradores (ADR-0018). Por eso el PR es el punto en el que se puede comprobar la identidad: GitHub autentica a quien lo abre.

## Opciones evaluadas

| Opción | Qué prueba | Coste | Problemas |
|---|---|---|---|
| **A. `decided_by` = autor del PR, comprobado por la CI** | Que la cuenta de GitHub que propone el veredicto es la que dice decidirlo | S: un subcomando y un job | Una cuenta con un agente autorizado (como esta) abre PRs en nombre de su titular: la identidad es la de la cuenta, no la de la mano que teclea |
| B. Commit firmado (GPG/SSH) por `decided_by` | Que una clave asociada a esa cuenta firmó el commit | M: claves por persona, comprobación de firmas en la CI | Exige que cada persona configure la firma. Un agente con acceso a la clave firma igual. No añade nada a A mientras `main` solo acepte PRs |
| C. Aprobación (review) de `decided_by` en el PR | Que esa cuenta aprobó el cambio | M: disparador por review y re-ejecución | Nadie puede aprobar su propio PR, así que el titular de un veredicto propio necesitaría a otra persona |
| D. Solo texto (hoy) | Nada | — | El problema que motiva este ADR |

## Decisión

**Opción A.**

1. **Regla.** En un PR, comparando el catálogo de la base con el del PR:
   - **Solo quien decidió un veredicto puede cambiarlo o retirarlo:** volverlo a `untested`, borrar la entrada o **sustituirlo por uno propio**. Esto último lo detectó la revisión de seguridad antes del merge.
   - Todo veredicto **añadido o cambiado** (estado distinto de `untested`) debe tener `decided_by` igual al autor del PR.
   - Los veredictos que no cambian no se comprueban, así que re-verificar una entrada con veredicto (`/add-tool` en modo actualización) no exige a quien lo decidió.
   - La comparación de logins no distingue mayúsculas, igual que GitHub.
2. **Implementación.** `trustfold check-verdicts <base> <head> <autor>` (`cmd/trustfold/verdicts.go`), ejecutado por el workflow `verdict-author.yml` con `pull_request_target`, para que **el PR no pueda falsificar su propio check**. Con `pull_request` (como el resto de la CI), un PR podría modificar el comprobador o el job y pasar. Por eso:
   - El workflow y el comprobador salen del commit **base**: el checkout es `base.sha` y el binario se compila ahí.
   - El catálogo del PR se lee **solo como datos**: `git archive` de `head.sha`, y solo archivos regulares, sin seguir enlaces simbólicos. No se compila ni se ejecuta nada del PR.
   - No hay secretos, `permissions: contents: read`, y el token no se guarda.
   - El autor sale de `pull_request.user.login`, que da GitHub y no los archivos del PR, y se pasa por variables de entorno, sin interpolarlo en el script.
3. **Obligatorio.** `verdict-author` se añade a los checks requeridos de la protección de `main` (endurecer, Nivel B; ADR-0018).
4. **Commit firmado (B):** no se exige ahora. Se puede añadir más adelante como segunda condición si `main` deja de aceptar solo PRs o si hay contribuciones con cuentas compartidas.

## Consecuencias

- Quien decide abre el PR de su veredicto. `/verdict` y `CONTRIBUTING.md` §4 lo dicen. Un tercero puede transcribir un veredicto dictado, pero el PR tiene que abrirlo quien decide.
- **Límite declarado:** la regla prueba qué cuenta de GitHub propuso el veredicto, no que una persona lo tecleara. Que el veredicto es humano lo sostiene el proceso: el agente nunca decide (ADR-0003, `CLAUDE.md`), y la cuenta responde de lo que se publica con ella.
- `checkVerdicts` tiene tests para cada caso: alta, cambio, retirada, borrado, sin cambios, mayúsculas y autor vacío. También se reprodujo el PR #11: pasa con `IanBertoni` y falla con otro autor.
- Los veredictos ya en `main` (`mcp-inspector`, PR #11, autor `IanBertoni` = `decided_by`) cumplen la regla.
- `pull_request_target` solo usa la versión del workflow que está en `main`: el check empieza a correr en los PRs posteriores al que lo introduce. En ese PR no cambia ningún veredicto.

## Condición de supersesión

- Reabrir si GitHub deja de exponer el autor del PR en el evento, si se admiten cambios a `main` fuera de un PR, o si hacen falta veredictos colectivos (varias personas).
