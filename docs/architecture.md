# Arquitectura lógica de TrustFold

Estado: diseño de Fase 0. Sin código. Las decisiones que lo justifican están en [`decisions/`](decisions/).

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
        (archivos + CLI + plugin Claude Code; MCP más tarde)
```

## 1. Catálogo

- Archivos YAML, uno por herramienta, en `catalog/tools/`. Contrato: [schema.md](schema.md).
- Es la única fuente de estado. No hay base de datos: git aporta historial, revisión y autoría.
- Cada escritura pasa por validación de schema, sin excepción (hook en Fase 0, validador determinista en Fase 1, CI en Fase 2).

## 2. Canalización de verificación

- Orquestada por el subagente `verifier`, que **no puede escribir** en el repositorio.
- Llama a motores externos intercambiables (ADR-0003) y devuelve un informe con el bloque `verification` propuesto.
- Detalle: [verification.md](verification.md).

## 3. Capa de exposición al agente

Según el [ADR-0004](decisions/0004-mvp-capa-de-exposicion.md):

- **MVP:** el propio repositorio (cualquier agente lee YAML) + CLI de solo lectura (Fase 1: `list`, `show`, `search`, `validate`) + plugin de Claude Code (empaqueta `.claude/commands`, `agents` y `skills`).
- **Después:** un servidor MCP que envuelva los comandos de solo lectura de la CLI.

## 4. Flujo de contribución

1. `/add-tool <repo_url>`: recoge `source` y `promise` preguntando a la persona. No se inventa nada.
2. `verifier` produce la evidencia (o la deja en `pending` si no hay motores todavía, como en Fase 0).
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

- **Fase 0 (actual):** contratos, configuración de agente, ADRs.
- **Fase 1:** validador generado desde `schema.md`, CLI de solo lectura, evaluación e integración de motores de evidencia, primeras entradas reales.
- **Fase 2:** CI que valide cada PR, empaquetado del plugin, revisión del ADR-0004 (MCP).
