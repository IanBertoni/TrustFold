---
description: Ejecuta la canalización de verificación sobre una URL (solo informe, no escribe el catálogo)
argument-hint: <repo_url>
---

Verifica: $ARGUMENTS

1. Lanza el subagente `verifier` con esa URL. Debe seguir la skill `verification-procedure`.
2. Muestra su informe tal cual: resumen, bloque `verification`, fuentes consultadas y señales.
3. Si la URL ya existe en `catalog/tools/`, compara la evidencia nueva con la guardada y señala las diferencias (commit, licencia, archivado).
4. **No modifiques ningún archivo.** Si la persona quiere guardar la evidencia, propón `/add-tool` (entrada nueva) o una reescritura completa de la entrada existente con confirmación.
