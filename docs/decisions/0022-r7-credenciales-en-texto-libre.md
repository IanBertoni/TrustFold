# ADR-0022 — Regla R7: ninguna credencial reconocible en la entrada; `schema.md` 0.3.0

- **Estado:** Aceptada, 2026-12-07. Aprobado por: agente, por **delegación explícita del director** limitada a esta sesión (ADR-0009).
- **Fecha:** 2026-12-07
- **Origen:** deuda 12 ("secretos en campos de texto libre", residual de ADR-0012), con prioridad alta desde que el repositorio es público (ADR-0018).
- **Cambia el contrato:** `schema.md` 0.2.0 → **0.3.0** (el conjunto de entradas válidas se reduce; regla de versionado de ADR-0015).

## Contexto

- `promise`, `name`, `source.author`, `verdict.notes` y los `summary` de los hallazgos son texto libre: hoy una entrada con un token pegado en `notes` **valida** y llega a `main`, que es público.
- `verify` ya redacta los tokens de GitHub en la salida de Scorecard (`internal/evidence`, `tokenLike`), pero eso no cubre lo que escribe una persona.
- Las escrituras en `catalog/` ya pasan por el validador en tres puntos: el hook de Claude Code (antes de escribir), el `pre-commit` (antes del commit) y la CI (antes del merge). La CI corre con la rama protegida (ADR-0018).

## Criterios

Detectar **antes** de que el secreto llegue a un commit o a un PR público; un único lugar de verdad; pocos falsos positivos en prosa; ninguna dependencia nueva; coherencia con el contrato (ADR-0011, principio 8).

## Opciones evaluadas

| Opción | Cuándo detecta | Dónde vive | Falsos positivos | Dependencias |
|---|---|---|---|---|
| **A. Regla R7 en el validador de producción** | **Antes de escribir** (hook), antes del commit y antes del merge | `internal/validator`, anclada en `schema.md` | Bajos (solo formatos con prefijo conocido) | Ninguna |
| B. Escáner aparte (gitleaks) en la CI | Después del push: el secreto ya está en un PR **público** | Workflow | Bajos | Binario nuevo en la CI |
| C. Solo la CI | Igual que B | Igual que B | — | — |
| D. Reglas `deny` en `.claude/settings.json` | No aplica: `deny` filtra rutas y comandos, no el contenido de un Write | Configuración | — | — |
| E. A + B | Antes de escribir, y además en archivos fuera del catálogo | Ambos | Bajos | Binario en la CI |

**Se descarta B/C como defensa de esta deuda:** detectan cuando el secreto ya es público. **D no sirve** para contenido. **E** amplía el alcance a todo el repositorio, que no es esta deuda; la auditoría manual con gitleaks (D-048) cubre ese caso por ahora.

## Decisión

**Opción A.**

1. `schema.md` añade la regla cruzada **R7**: ningún valor de texto de la entrada (en cualquier campo y a cualquier profundidad) contiene una credencial con formato reconocible. Los tipos se enumeran en el propio `schema.md`, y un test de coherencia comprueba que coinciden con los del validador (ADR-0011).
2. Solo formatos con **prefijo o estructura inequívocos**: tokens de GitHub (`ghp_`/`gho_`/`ghu_`/`ghs_`/`ghr_` y `github_pat_`), claves de acceso de AWS (`AKIA`/`ASIA`), claves de Anthropic (`sk-ant-`), de OpenAI (`sk-`), de Slack (`xox?-`) y de Google (`AIza`), tokens de GitLab (`glpat-`) y de npm (`npm_`), cabeceras de clave privada PEM, JWT y URLs con usuario y contraseña. **No** se usa detección por entropía: en prosa da demasiados falsos positivos.
3. El error **nunca repite el valor**: indica el campo y el tipo de credencial. Así el secreto no se copia al log del hook, de la CI ni a la conversación del agente.
4. `schema_version` sube a **0.3.0**: las 2 entradas del catálogo y todos los fixtures se migran (las entradas con Write + hook, ADR-0012).
5. Fixtures (principio 8): uno inválido `r7-*` con un token falso, marcado `gitleaks:allow` para que la auditoría con gitleaks no lo cuente, y uno válido con prosa que **menciona** formatos de token sin contener ninguno. Los tests unitarios generan tokens falsos en tiempo de ejecución, para no dejar literales con forma de secreto en el código.

## Consecuencias

- Deuda 12 cerrada para el catálogo.
- **Límite conocido:** un secreto sin formato reconocible (una contraseña, un token propietario) pasa. R7 reduce el riesgo, no lo elimina. La regla de `CONTRIBUTING.md` sigue siendo la defensa principal.
- Fuera del catálogo (documentos, código), la defensa sigue siendo la auditoría con gitleaks (D-048). Integrar gitleaks en la CI sería otra decisión.
- Las entradas 0.2.0 dejan de validar: no hay entradas de terceros fuera del repositorio, así que la migración es completa en este cambio.

## Condición de supersesión

Reabrir si R7 da falsos positivos en entradas reales, o si se decide escanear todo el repositorio en la CI (opción E).
