---
description: Cierre ordenado de sesión. Actualiza progress.md y resume los cambios pendientes de aprobación
---

Cierra la sesión de trabajo en TrustFold:

1. Repasa lo hecho en esta sesión (conversación y, si hay git, `git status` y `git diff --stat`).
2. Actualiza `progress.md` como **tablero**, no como diario:
   - Mueve elementos entre "En curso", "Siguiente" y "Hecho".
   - Añade las decisiones nuevas (con enlace a su ADR) y las preguntas abiertas.
   - Añade **una** entrada a la bitácora: fecha, objetivo de la sesión, resultado y siguiente paso. Breve.
3. Comprueba la coherencia: si cambió el schema, ¿se subió `schema_version` y hay un ADR? Si se tomó una decisión de arquitectura, ¿tiene ADR?
4. Lista para el director los cambios sin commitear y propone un mensaje de commit. **No hagas commit ni push** sin aprobación explícita.
