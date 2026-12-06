---
description: Flujo guiado para añadir una herramienta al catálogo de TrustFold
argument-hint: <repo_url>
---

Añade al catálogo la herramienta de: $ARGUMENTS

Sigue estos pasos en orden. Si alguno falla, detente e informa; no improvises.

1. **Datos de la persona.** Pregunta (no deduzcas) lo que falte:
   - Plataforma, URL y autor de la fuente donde la descubrió (la URL puede ser `null` si no la conserva).
   - Fecha en que la vio.
   - La promesa: qué decía la fuente que hace la herramienta.
2. **Duplicados.** Busca el `repo_url` en `catalog/tools/`. Si ya existe, detente y muestra la entrada.
3. **Evidencia.** Ejecuta `bin/trustfold verify <repo_url>` (no escribe; ver `/verify`) y lanza el subagente `verifier` para revisar su salida. Usa el bloque `verification` impreso **tal cual**. Si no hay bloque (código 2), la entrada va con `verification.status: pending`.
4. **Borrador.** Construye la entrada según `docs/schema.md`, con `verdict.status: untested` y el resto de `verdict` en `null`. **Nunca** pongas otro veredicto: eso lo hace la persona en un paso aparte.
5. **Curaduría.** Lanza el subagente `curator` con el borrador y el informe. Si RECHAZA, muestra los motivos y aplica los cambios solo si la persona los acepta.
6. **Escritura.** Muestra el YAML final y pide confirmación. Después escríbelo con **Write** en `catalog/tools/<id>.yaml` (Edit y MultiEdit los bloquea el hook en `catalog/`: siempre se reescribe la entrada completa, ADR-0012). El hook ejecuta el binario `trustfold`; si bloquea, corrige la causa y no busques rodeos.
7. **Registro.** Añade una línea en la sección "Hecho" de `progress.md`. No hagas commit.
