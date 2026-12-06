# ADR-0005 — Renombre de `Tool-trust` a TrustFold

- **Estado:** Aceptada (ejecución del renombre en GitHub pendiente de aprobación del director)
- **Fecha:** 2026-12-06

## Contexto

El repositorio nació como `Tool-trust`. Existe un escáner de seguridad llamado **ToolTrust**. Que los nombres casi coincidan provoca:

- Confusión de producto: TrustFold *no* es un escáner; usa escáneres como fuente de evidencia (ADR-0003).
- Mala posición en buscadores frente a un proyecto ya establecido.
- Riesgo de que parezca suplantación o derivado no oficial.

## Decisión

El proyecto se llama **TrustFold** a partir de ahora: "fold" como redil o carpeta, un lugar donde se reúnen herramientas que ya han pasado un filtro. Ese nombre, y no "Tool-trust", aparece en todos los documentos, comandos y el README.

## Implicaciones para la descripción pública

- El nombre aporta distintividad; el **descubrimiento depende de la descripción**. El "About" de GitHub debe incluir: *MCP, Claude Code, AI agent tools, verified toolbox, trust layer, supply chain*.
- Texto propuesto para el About (≤ 350 caracteres):
  > TrustFold — a verified toolbox and trust layer for AI agent tools: MCP servers, Claude Code plugins and skills. Automated supply-chain evidence plus a human verdict on whether each tool keeps its promise.
- Topics aplicados el 2026-12-06 (elegidos por el director; sustituyen a la propuesta inicial): `mcp`, `claude-code`, `ai-agents`, `tool-registry`, `supply-chain-security`, `developer-tools`.
- No mencionar ToolTrust en la descripción pública: la diferenciación se explica en el README sin compararse.

## Estado de ejecución

1. Hecho: repositorio renombrado a `IanBertoni/TrustFold` (el nombre antiguo redirige).
2. Hecho (2026-12-06): About y topics aplicados con `gh repo edit`.
3. Pendiente: comprobar la disponibilidad de "TrustFold" en GitHub, npm y PyPI antes de publicar paquetes en Fase 1 (no verificado en esta sesión).
