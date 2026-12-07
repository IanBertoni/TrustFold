---
description: Flujo guiado para añadir una herramienta al catálogo de TrustFold, o re-verificar una que ya está
argument-hint: <repo_url | id>
---

Añade al catálogo, o re-verifica, la herramienta de: $ARGUMENTS

Sigue estos pasos en orden. Si alguno falla, detente e informa; no improvises.

1. **¿Nueva o existente?** Busca el `repo_url` (o el `id`) en `catalog/tools/`.
   - **No existe → modo alta.** Sigue en el paso 2.
   - **Existe → modo actualización.** Muestra la entrada y salta al paso 3. Se conservan `id`, `name`, `kind`, `tags`, `added_at`, `source`, `promise` y **`verdict`**. Solo se cambian si la persona lo pide expresamente, y nunca `verdict`: para eso está `/verdict`.
2. **Datos de la persona (solo en modo alta).** Pregunta (no deduzcas) lo que falte:
   - Plataforma, URL y autor de la fuente donde la descubrió (la URL puede ser `null` si no la conserva).
   - Fecha en que la vio.
   - La promesa: qué decía la fuente que hace la herramienta.
3. **Evidencia.** Ejecuta `bin/trustfold verify <repo_url>` (no escribe; ver `/verify`) y lanza el subagente `verifier` para revisar su salida. Usa el bloque `verification` impreso **tal cual**. Si no hay bloque (código 2), en modo alta la entrada va con `verification.status: pending`; en modo actualización, detente y conserva la evidencia anterior.
4. **Borrador.**
   - **Modo alta:** construye la entrada según `docs/schema.md`, con `verdict.status: untested` y el resto de `verdict` en `null`. **Nunca** pongas otro veredicto: lo decide la persona en un paso aparte (`/verdict`).
   - **Modo actualización:** sustituye solo el bloque `verification` y muestra las diferencias con el anterior (commit, licencia, archivado, hallazgos). Además:
     - Si el veredicto no es `untested` y cambió el `commit_sha`, avisa de que el veredicto se decidió sobre la evidencia anterior. La persona decide si lo revisa con `/verdict`; tú no lo tocas.
     - Si hay `trials/<id>/definition.json` y cambió el `commit_sha`, avisa de que la regla T2 exige actualizar su `commit_sha` en el mismo PR (`docs/trials.md`). Si no, `validate-trials` falla.
5. **Curaduría.** Lanza el subagente `curator` con el borrador y el informe. Si RECHAZA, muestra los motivos y aplica los cambios solo si la persona los acepta.
6. **Escritura.** Muestra el YAML final (en modo actualización, el diff) y pide confirmación. Después escríbelo con **Write** en `catalog/tools/<id>.yaml` (Edit y MultiEdit los bloquea el hook en `catalog/`: siempre se reescribe la entrada completa, ADR-0012). El hook ejecuta el binario `trustfold`; si bloquea, corrige la causa y no busques rodeos.
7. **Registro.** Añade una línea en la sección "Hecho" de `progress.md`. No hagas commit.
