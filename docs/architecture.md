# Arquitectura lógica de TrustFold

Estado (2026-12-07): Fases 1 y 2 cerradas ([ADR-0014](decisions/0014-cierre-fase-1-sin-veredicto.md), [ADR-0023](decisions/0023-cierre-fase-2.md)); Fase 3 pendiente de su ADR de alcance. Las decisiones que lo justifican están en [`decisions/`](decisions/).

## Vista general

```
           descubrimiento (vídeo/post)
                     │
                     ▼
 ┌──────────── Flujo de contribución ────────────┐
 │ /add-tool ─► verifier (solo lectura) ─► curator │
 │                └── evidencia ──┘        │      │
 │                         escritura validada ◄─┘ │
 └───────────────────────┬────────────────────────┘
                         ▼
               ┌──────────────────┐
               │     Catálogo     │  catalog/tools/*.yaml
               │ (schema.md manda)│
               └────────┬─────────┘
                        ▼
              Capa de exposición al agente
     (archivos + CLI de solo lectura; plugin y MCP más tarde)
```

## 1. Catálogo

- Archivos YAML, uno por herramienta, en `catalog/tools/`. Contrato: [schema.md](schema.md).
- Es la única fuente de estado. No hay base de datos: git aporta historial, revisión y autoría.
- Cada escritura pasa por validación de schema, sin excepción (hook en Fase 0, validador determinista en Fase 1, CI en Fase 2).

## 2. Canalización de verificación

- `trustfold verify <id|url>` llama a los motores (Scorecard v5.7.0 comprobado por hash + API de GitHub; ADR-0008, ADR-0013) e **imprime** el bloque `verification`; nunca escribe el catálogo.
- El subagente `verifier`, que **no puede escribir** en el repositorio, revisa que el bloque sea coherente y venga de `verify`.
- Los motores son intercambiables (ADR-0003). El especialista MCP pasa a la Fase 3, condicionado a un candidato viable (ADR-0023).
- Detalle: [verification.md](verification.md).

## 3. Capa de exposición al agente

Según el [ADR-0004](decisions/0004-mvp-capa-de-exposicion.md):

- **MVP:** el propio repositorio (cualquier agente lee YAML) + CLI de solo lectura (**en `main`**: `list`, `show`, `search`, `validate`, con `--json`) + plugin de Claude Code (empaqueta `.claude/commands`, `agents` y `skills`; **aplazado**, fuera de la Fase 2 según ADR-0017).
- **Después:** un servidor MCP que envuelva los comandos de solo lectura de la CLI.

## 4. Flujo de contribución

1. `/add-tool <repo_url>`: recoge `source` y `promise` preguntando a la persona. No se inventa nada.
2. `trustfold verify` produce la evidencia (o no imprime bloque y la entrada queda en `pending`); el `verifier` la revisa.
3. `curator` revisa la propuesta contra los principios y no-goals de `CLAUDE.md` y emite aprobar o rechazar con motivos.
4. El agente principal escribe `catalog/tools/<id>.yaml` con **Write** (Edit/MultiEdit los bloquea el hook en `catalog/`, así que el validador siempre ve la entrada completa; ADR-0012).
5. El hook PreToolUse ejecuta el binario `trustfold` (determinista); si falla, la escritura se bloquea. El `pre-commit` de git vuelve a validar lo stageado.
6. Commit solo con aprobación explícita del director.

El veredicto (`verdict`) se actualiza en un paso aparte, siempre por una persona.

## Separación de roles

| Rol | Lee | Escribe catálogo | Decide veredicto |
|---|---|---|---|
| `verifier` (subagente) | repo + web | no | no |
| `curator` (subagente) | repo | no | no (recomienda) |
| Agente principal | todo | sí, vía Write + hook | no |
| Persona (director) | todo | aprueba commits | **sí** |

## Fases

- **Fase 0 (cerrada):** contratos, configuración de agente, ADRs.
- **Fase 1 (cerrada):** validador con JSON Schema escrito a mano y tests de coherencia con `schema.md` (ADR-0011), CLI de solo lectura, `verify` con Scorecard + API de GitHub, 2 entradas reales con evidencia (veredicto `untested`; ADR-0014).
- **Fase 2 (cerrada, [ADR-0023](decisions/0023-cierre-fase-2.md)):** (1) CI que compila y valida cada push y PR en Linux, macOS y Windows (`main` protegida, ADR-0018); (2) sandbox para veredictos reproducibles (ADR-0021, `trials/`). Criterio de salida cumplido: `mcp-inspector` con veredicto humano `partial`. El especialista MCP pasa a la Fase 3, condicionado a un candidato viable.
- **Fase 3:** sin alcance. Empieza con un análisis de brecha y un ADR de alcance aprobado por el director (ADR-0023).
- **Fuera de la Fase 2:** empaquetado del plugin y servidor MCP propio (ADR-0004 sigue vigente: aplazados, no descartados).
