# ADR-0012 — Escritura en `catalog/`: sin `deny`, hook determinista sobre Write/Edit/MultiEdit + `pre-commit`

- **Estado:** Aceptada, 2026-12-06. Aprobado por: agente, por **delegación explícita del director** limitada a esta sesión (ADR-0009).
- **Fecha:** 2026-12-06
- **Origen:** D-022. **Corrige** el diseño de permisos de Fase 0 ("Edit denegado, Write permitido bajo hook"), que no estaba en ningún ADR sino en `.claude/settings.json`, `CLAUDE.md` y `architecture.md`.

## Contexto

En Fase 0 se puso `deny: Edit(catalog/**)` para obligar a reescribir entradas completas con Write, de modo que el hook viera el archivo entero. Pero en Claude Code las reglas `Edit(...)` cubren **todas** las herramientas que editan archivos, Write incluido. Dos escrituras reales en `catalog/tools/` (una inválida y un control válido) fueron rechazadas por permisos, así que `/add-tool` nunca pudo escribir. Además, la regla no estaba anclada a la raíz y bloqueaba también cualquier `**/catalog/` (D-021).

Quitar un `deny` es relajar permisos: Nivel A (ADR-0009), delegado en esta sesión.

## Criterios

1. `/add-tool` funciona de extremo a extremo (escritura real en `catalog/`).
2. Ninguna entrada inválida llega a `main`.
3. Validación determinista (binario, no modelo).
4. Coherencia con `CLAUDE.md` y con la intención de Fase 0 (el validador ve siempre la entrada completa).
5. No abrir una vía para escribir secretos en `catalog/`.

## Opciones evaluadas

| Opción | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| **1. Quitar el `deny`; el hook bloquea Edit/MultiEdit y valida Write** | Sí | Sí junto con el `pre-commit` | Sí | Sí: la intención "entrada completa" pasa al hook | Sí (ver abajo) |
| **2. Mantener el `deny` y añadir un hook** | **No**: los permisos se evalúan antes que los hooks, así que Write nunca llega al hook (comprobado) | n/a | n/a | n/a | Sí |
| **3. Quitar el `deny` y confiar solo en el `pre-commit`** | Sí | Sí | Sí | **No**: el agente recibe el error tarde y entradas inválidas viven en el working tree | Sí |
| **4. `ask` humano en cada escritura de `catalog/`** | Sí | No por sí solo: un humano aprobando no es validar | No | Parcial | Sí |

No es posible un `deny` que afecte a Edit pero no a Write: la sintaxis de permisos no distingue entre esas herramientas.

## Decisión

**Opción 1 con la opción 3 como segunda capa (defensa en profundidad):**

1. `.claude/settings.json`: se **elimina** `Edit(catalog/**)` de `deny`.
2. El hook `PreToolUse` pasa a `matcher: "Write|Edit|MultiEdit"` y ejecuta `bin/trustfold hook claude`:
   - **Edit/MultiEdit** sobre `catalog/` → bloqueados (exit 2): las entradas se reescriben completas con Write, así que el validador siempre ve la entrada entera (la intención de Fase 0).
   - **Write** sobre `catalog/` → solo pasa una entrada válida en `catalog/tools/<id>.yaml` (schema 0.2.0, R1–R6, U1, `id` único).
   - Las rutas se resuelven igual en los dos lados (enlaces, junctions, nombres 8.3) y se comparan sin distinguir mayúsculas. Cualquier fallo del binario se trata como bloqueo (fail closed, D-024).
3. `scripts/git-hooks/pre-commit` revalida el catálogo **stageado**. Cubre escrituras por Bash y clones donde el hook de Claude Code no se ejecutó.
4. Los archivos que hacen cumplir estas reglas (`bin/`, `cmd/trustfold/`, `internal/validator/`, `scripts/hooks/`, `scripts/git-hooks/`) pasan a `ask` en permisos: el agente no puede debilitarlos sin aprobación humana. Es un endurecimiento (Nivel B), incluido aquí por coherencia.

## Secretos (criterio 5)

Quitar el `deny` no abre una vía nueva:

- En `catalog/` solo entran archivos `catalog/tools/<id>.yaml`. Cualquier otro nombre (`.env`, `key.pem`, `README`) lo bloquean el hook y el `pre-commit`.
- Cada entrada tiene campos cerrados (`additionalProperties: false`), tipos y enums.
- `.gitignore` y las reglas `Read(.env*)` no cambian.

**Riesgo residual:** un secreto pegado en un campo de texto libre (`promise`, `notes`, `name`) pasaría la validación. Ya era posible antes por Bash. Queda como deuda: escaneo de patrones de secretos en el validador.

## Consecuencias

- `/add-tool` puede escribir. Verificado en vivo: una entrada válida escrita con Write en `catalog/tools/` fue aceptada tras quitar el `deny` (luego se retiró, porque las entradas reales entran por `/add-tool`).
- **El hook nuevo no se ha probado en vivo en esta sesión:** Claude Code toma una foto de los hooks al iniciar la sesión, y esta sesión empezó sin hooks de proyecto. Se verificó con el payload exacto del protocolo contra el binario real (8 casos) y con tests unitarios (16 casos). **Prueba en vivo: primera tarea de la siguiente sesión** (deuda).
- `CLAUDE.md`, `architecture.md` y `/add-tool` dejan de decir "Edit denegado" y pasan a decir "Edit/MultiEdit bloqueados por el hook".

## Condición de supersesión

Reabrir si Claude Code permite reglas de permisos por herramienta concreta (Edit sin Write), si una entrada inválida llega a `main`, o si el hook se ejecuta de forma no fiable (timeouts) en la práctica.
