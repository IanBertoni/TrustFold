# ADR-0020 — Trazas locales menores: se aceptan, sin reescribir historial; corrección de un hecho de ADR-0018

- **Estado:** Aceptada, 2026-12-07. Aprobado por: agente, por **delegación explícita del director** limitada a esta sesión (ADR-0009).
- **Fecha:** 2026-12-07
- **Supera parcialmente:** [ADR-0018](0018-repositorio-publico.md), solo en la frase del paso 1 que dice que el nombre corto `MARKIN~1` "no revela nada más allá del usuario de GitHub". El resto de ADR-0018 sigue vigente.
- **Origen:** deuda 25 (D-048).

## Contexto

La auditoría con gitleaks v8.30.1 (D-048) encontró **0 secretos** en todo el historial. Quedan trazas menores que no son secretos:

| Traza | Dónde | Qué revela |
|---|---|---|
| `MARKIN~1` | Commits `59ded89` y `fcfe968`; **todavía** en ADR-0018, línea 36 | Las 6 primeras letras del usuario local de Windows, distinto del usuario de GitHub |
| Nota sobre "el límite de uso" | Commit `f3ad4e6` | Que una sesión de trabajo se interrumpió |
| "instalado con winget … (scope `repo`)" | Commit `c78f96e` | Cómo se instaló `gh` y el scope del token (no el token) |

En el contenido actual, todas salvo la de ADR-0018 ya están saneadas (D-048).

**Corrección de un hecho:** ADR-0018 dice que `MARKIN~1` "no revela nada más allá del usuario de GitHub". Es falso: el usuario de GitHub es `IanBertoni` y `MARKIN~1` es otro nombre. Lo que revela es poco (un prefijo truncado de un nombre de usuario local), pero la afirmación era incorrecta.

## Criterios

Coste frente a beneficio; coherencia con la regla de `CLAUDE.md` ("los ADR aceptados no se reescriben; solo se actualiza su línea de estado para enlazar el que los supera"); riesgo de reescribir el historial; valor real de borrar trazas menores.

## Opciones evaluadas

| Opción | Coste | Regla de ADRs | Riesgo | Valor |
|---|---|---|---|---|
| 1. No hacer nada y aceptar | Nulo | Respeta, pero deja una afirmación falsa sin corregir | Nulo | La falsedad queda en un documento de decisión |
| 2. Reescribir el historial (`git filter-repo`) | Alto: force push con `main` protegida (hay que desactivar la protección), SHAs nuevos en todas las referencias de los ADRs y `progress.md`, y forks o clones ya existentes desincronizados | Exige una excepción a la prohibición de force push | Alto | **Bajo**: el repositorio fue público sin estas trazas saneadas, así que pueden estar ya copiadas, y ninguna es un secreto |
| 3. Excepción para editar la línea 36 de ADR-0018 | Bajo | **Rompe** la regla con un precedente ("se puede editar un ADR aceptado si…") | Bajo | Quita la traza del contenido actual |
| **4. ADR nuevo que corrige el hecho y acepta las trazas; ADR-0018 solo cambia su línea de estado** | Bajo | **Respeta** la regla tal como está escrita | Nulo | Corrige la falsedad, que es lo que importa; la traza queda donde ya estaba |

Un "addendum" dentro de ADR-0018 también sería reescribirlo: la regla solo permite tocar la línea de estado. Por eso la opción 4 se hace con un ADR aparte.

## Decisión

**Opción 4.**

1. Las tres trazas quedan **aceptadas** en el historial, y la de ADR-0018 en el contenido actual. Ninguna es un secreto ni un dato de contacto. Borrarlas exigiría reescribir el historial y no garantizaría que desaparezcan.
2. La afirmación de ADR-0018 queda **corregida aquí**: `MARKIN~1` revela un prefijo del usuario local de Windows, distinto del de GitHub. Se acepta igualmente.
3. La línea de estado de ADR-0018 enlaza este ADR. Nada más de ADR-0018 cambia.
4. Se mantiene la prohibición de reescribir el historial y de hacer force push.

## Consecuencias

- La deuda 25 se cierra.
- Las auditorías futuras de gitleaks (y, desde [ADR-0022](0022-r7-credenciales-en-texto-libre.md), el validador) buscan secretos. Las trazas de este tipo no son secretos y no se vuelven a abrir salvo que aparezca un dato de contacto o una credencial.

## Condición de supersesión

Reabrir si aparece en el historial un secreto real o un dato personal de contacto. En ese caso hay que rotar la credencial **primero**, y la reescritura del historial se decide con su propio ADR.
