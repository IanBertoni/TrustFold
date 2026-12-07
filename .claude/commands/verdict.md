---
description: Transcribe el veredicto humano que dicta una persona sobre una entrada del catálogo (el agente nunca lo decide)
argument-hint: <id>
---

Transcribe el veredicto que una persona dicta para la entrada: $ARGUMENTS

**El veredicto es de la persona** (ADR-0003, `CONTRIBUTING.md` §4). Tú solo lo transcribes. No sugieras un estado, no redactes ni mejores las `notes` y no completes por tu cuenta nada que la persona no haya dicho. Sigue estos pasos en orden. Si alguno falla, detente e informa; no improvises.

1. **Entrada.** Lee `catalog/tools/<id>.yaml`. Si no existe, detente: primero hay que añadirla con `/add-tool`.
2. **Dictado.** Pregunta (no deduzcas) lo que falte:
   - `status`: `fulfilled`, `partial`, `not_fulfilled` o `rejected`.
   - `notes`: el texto exacto. Se copia literalmente.
   - `decided_by`: el usuario de GitHub de la persona. **Debe ser también quien abra el PR**: la CI rechaza un veredicto nuevo o cambiado cuyo `decided_by` no coincida con el autor del PR.
   - `decided_at`: la fecha de la decisión (`YYYY-MM-DD`). Confírmala aunque sea hoy.
3. **Comprobaciones previas.** Avisa y detente si no se cumplen:
   - **R1:** `fulfilled` o `partial` exigen `verification.status: completed`.
   - **R2:** `decided_by`, `decided_at` y `notes` no pueden estar vacíos.
   - **R6:** si `archived: true` y el estado es `fulfilled`, las `notes` deben mencionar el archivado.
   - **R7:** no puede haber credenciales en las `notes`.
   - Si el veredicto se apoya en una prueba del sandbox, las `notes` deben citar el registro (`trials/<id>/<archivo>.json`) y el `run_id` (`docs/trials.md`). Si faltan, pídeselas a la persona; no las añadas tú.
4. **Confirmación.** Muestra el bloque `verdict` resultante y pide a la persona que confirme que es literalmente lo que dictó.
5. **Escritura.** Reescribe la entrada **completa** con **Write**: todo igual byte a byte salvo el bloque `verdict` (Edit y MultiEdit los bloquea el hook, ADR-0012). El hook ejecuta el validador; si bloquea, informa de la causa y no busques rodeos.
6. **Comprobación.** Ejecuta `bin/trustfold validate` y muestra el diff de la entrada: solo deben cambiar las líneas de `verdict`.
7. **Registro.** Añade una línea en la sección "Hecho" de `progress.md`. No hagas commit. El PR lo abre la persona del `decided_by`, o se abre con su cuenta.
