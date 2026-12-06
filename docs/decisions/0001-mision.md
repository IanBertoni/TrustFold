# ADR-0001 — Misión y alcance de TrustFold

- **Estado:** Aceptada
- **Fecha:** 2026-12-06
- **Decisores:** Director del proyecto, Claude Code (Fase 0)

## Contexto

Los programadores descubren repositorios, plugins y servidores MCP en redes sociales (Instagram, YouTube, TikTok) más rápido de lo que pueden evaluarlos. Los agentes de coding (Claude Code, Cursor, etc.) acumulan herramientas externas sin un criterio de confianza común. Las listas "awesome" no verifican, y los escáneres de seguridad no juzgan si la herramienta cumple lo que prometía el vídeo que la dio a conocer.

## Decisión

TrustFold es una **capa personal de curaduría y verificación** de herramientas para agentes de IA. Cada entrada del catálogo combina:

1. **Evidencia automática** de salud técnica (actividad, licencia, seguridad, calidad), producida por herramientas.
2. **Veredicto humano** sobre si la herramienta cumple la *promesa* de su fuente.

El catálogo debe ser portable entre agentes: es un formato de datos, no una integración atada a un agente concreto.

## No-goals

- No es un gestor de paquetes: no instala ni actualiza MCPs ni plugins.
- No ejecuta código de terceros fuera de un sandbox.
- No es una awesome-list: ninguna entrada se publica sin pasar por el schema y la canalización de verificación.
- No es un escáner de seguridad propio: usa motores existentes como fuente de evidencia (ver ADR-0003).

## Consecuencias

- El valor del proyecto está en el **contrato de datos** (`docs/schema.md`) y en la disciplina del flujo, no en el código.
- El veredicto es personal y subjetivo por diseño, así que debe quedar siempre atribuido (`decided_by`) y separado de la evidencia.
