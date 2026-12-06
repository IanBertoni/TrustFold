# ADR-0004 — MVP de exposición al agente: catálogo + CLI + plugin de Claude Code (sin servidor MCP propio)

- **Estado:** Aceptada
- **Fecha:** 2026-12-06

## Contexto

Los agentes necesitan consultar el catálogo ("¿qué herramienta verificada tengo para X?"). Opciones:

- **A. Servidor MCP propio desde el inicio.** Portable entre agentes compatibles con MCP.
- **B. Catálogo en archivos + CLI + plugin de Claude Code** (comandos, subagentes y skills empaquetados).

## Decisión

**B para el MVP.** El servidor MCP queda como Fase posterior, con su propio ADR.

## Razones

- **Dogfooding:** la capa `.claude/` de este repo ya es el prototipo del plugin; empaquetarla cuesta poco.
- **Superficie de ataque:** un proyecto sobre confianza no debería estrenarse con un servicio en ejecución que expone datos a agentes antes de tener el contrato estable.
- **Portabilidad real:** la portabilidad la da el **formato de datos** (YAML validado por schema), legible por cualquier agente leyendo el repo. MCP añade comodidad, no portabilidad básica.
- **Coste:** un servidor MCP obliga a versionar una API además del schema. Mejor estabilizar el schema primero.

## Consecuencias

- Cursor y otros agentes consumen el catálogo leyendo los archivos o mediante la CLI hasta que exista el servidor MCP.
- La CLI (Fase 1) debe tener comandos de solo lectura (`list`, `show`, `search`) que mañana puedan envolverse como herramientas MCP sin rediseño.
- Disparador para reabrir la decisión: schema en `v1` estable + al menos un usuario que pida consultar desde un agente distinto de Claude Code.
