---
description: Ejecuta la canalización de verificación sobre una URL (solo informe, no escribe el catálogo)
argument-hint: <repo_url>
---

Verifica: $ARGUMENTS

1. Ejecuta `bin/trustfold verify $ARGUMENTS` (Bash; requiere `GITHUB_AUTH_TOKEN` y Scorecard v5.7.0, ver `docs/verification.md`). El comando **no escribe** nada; solo imprime un bloque `verification:`.
   - Código 0: bloque `completed`. Código 1: bloque `failed` (muéstralo con su aviso). Código 2: sin bloque (explica la causa: rate limit, repo inexistente, binario…).
2. Lanza el subagente `verifier` con la URL y la salida del comando, para que revise el bloque contra la skill `verification-procedure` y señale riesgos. No le pidas que recalcule la evidencia.
3. Si la URL ya existe en `catalog/tools/`, compara la evidencia nueva con la guardada y señala las diferencias (commit, licencia, archivado, hallazgos).
4. **No modifiques ningún archivo.** Si la persona quiere guardar la evidencia, propón `/add-tool` (entrada nueva) o una reescritura completa de la entrada existente con confirmación.
