# Glosario

- **Agente:** asistente de IA capaz de usar herramientas y modificar un entorno (Claude Code, Cursor…).
- **MCP (Model Context Protocol):** protocolo abierto para que un agente se conecte a servidores que exponen herramientas, recursos y prompts. Un *servidor MCP* es un tipo de herramienta del catálogo (`kind: mcp-server`).
- **Plugin (de Claude Code):** paquete que agrupa comandos slash, subagentes, skills, hooks y/o servidores MCP para instalarlos juntos.
- **Skill:** carpeta con un `SKILL.md` que da a un agente un procedimiento reutilizable; se carga cuando la tarea lo requiere.
- **Subagente:** agente secundario con prompt, herramientas y permisos propios, invocado por el agente principal para un rol acotado (p. ej. `verifier`).
- **Hook:** acción que el harness de Claude Code ejecuta automáticamente en un evento (antes de usar una herramienta, al iniciar sesión…). No depende de que el modelo "se acuerde".
- **Catálogo:** conjunto de entradas en `catalog/tools/*.yaml`, conforme a `docs/schema.md`.
- **Entrada:** un archivo del catálogo que describe una herramienta.
- **Source (fuente):** contenido (vídeo, post, artículo) donde se descubrió la herramienta.
- **Promise (promesa):** lo que la fuente afirma que hace la herramienta, parafraseado de forma verificable.
- **Evidence (evidencia):** datos objetivos producidos por herramientas sobre actividad, licencia, seguridad y calidad, atados a un commit y una fecha.
- **Engine (motor):** herramienta externa que produce evidencia (p. ej. un escáner de seguridad).
- **Verification:** bloque del schema con la evidencia y su estado.
- **Verdict (veredicto):** juicio humano, atribuido y razonado, sobre si la herramienta cumple su promesa.
- **Trust layer (capa de confianza):** la combinación de evidencia + veredicto que permite decidir si un agente debe usar una herramienta.
- **Supply chain (cadena de suministro):** el conjunto de dependencias externas que entran en tu entorno; aquí, las herramientas que se dan a los agentes.
- **ADR (Architecture Decision Record):** documento corto que registra una decisión, su contexto y sus consecuencias. Viven en `docs/decisions/`.
