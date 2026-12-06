# ADR-0013 — Mapeo de Scorecard: umbral de hallazgos ponderado por riesgo y texto original en inglés

- **Estado:** Aceptada, 2026-12-06. Aprobado por: agente, por **delegación explícita del director** limitada a esta sesión (ADR-0009).
- **Fecha:** 2026-12-06
- **Concreta:** [ADR-0008](0008-motores-de-evidencia.md) ("check con score < umbral → finding", sin fijar el umbral). **No cambia `schema.md`** (sigue en 0.2.0): no hay campos nuevos.
- **Datos:** salidas reales del trial (`internal/evidence/testdata/scorecard/`, D-029).

## Corrección de premisa

El brief habla de mapear el umbral "a `verification.verdict`". Ese campo no existe. El umbral solo decide qué checks se convierten en `verification.evidence.security.findings[]`. El `verdict` lo escribe una persona y es un bloque aparte (ADR-0003).

## Decisión 2: umbral de hallazgos

### Criterios

Alineación con una capa de confianza (mejor falsos positivos que falsos negativos), reproducibilidad, trazabilidad para quien escribe el veredicto, y que no haga falta ningún campo nuevo en el schema.

### Opciones medidas sobre los 3 repos del trial

| Opción | TrustFold | go-yaml | servers | Qué se pierde |
|---|---|---|---|---|
| 1. `score < 5` + `Vulnerabilities < 10` (propuesta del trial) | 10 | 3 | 5 | **Riesgo alto con score imperfecto:** `Branch-Protection=8` (go-yaml), `Branch-Protection=5` y `Token-Permissions=9` (servers) |
| 2. Solo checks Critical/High con `score < 10` | 5 | 2 | 3 | **Supply chain de riesgo medio:** `Pinned-Dependencies=4`, `SAST=0`, `Fuzzing=0` (servers) |
| **3. `score < 5` en cualquier check + `score < 10` en checks Critical/High** (Vulnerabilities es High) | 10 | 4 | 7 | Solo `License=9` (riesgo bajo, licencia detectada) |
| 4. Cualquier check `< 10` | 10 | 4 | 8 | Nada, pero añade ruido de riesgo bajo |

### Decisión

**Opción 3, formulada como regla ponderada por el riesgo que publica Scorecard:**

> Un check con `score ≥ 0` es un hallazgo si
> - su riesgo es **Critical o High** y `score < 10` (cualquier imperfección), o
> - su riesgo es **Medium o Low** y `score < 5`.
>
> `score = -1` (inconcluso o no aplicable: sin releases, sin workflows) **no** es hallazgo.

- **Por qué:** es la unión de 1 y 2. No pierde ningún hallazgo de riesgo alto ni ningún hallazgo de supply chain de riesgo medio claramente malo, y a diferencia de la opción 4 no informa de imperfecciones menores en checks de bajo riesgo.
- **Reproducible:** depende solo de `score` y de la tabla de riesgos de la versión fijada (`checks.yaml` de v5.7.0).
- **Por qué no se informa de `-1`:** en los fixtures, los `-1` son casos no aplicables (`Signed-Releases` sin releases, `Dangerous-Workflow` sin workflows). Informar de ellos sería ruido sistemático. **Riesgo aceptado:** un check Critical/High inconcluso por un error de Scorecard no aparece. Mitigación: la persona que revisa puede consultar la salida completa de Scorecard (ver trazabilidad).

### Trazabilidad

La entrada registra en `verification.engines[]`, además del motor, la **versión del mapeo** (`{name: trustfold-scorecard-map, version: "1"}`). Con la tupla (`commit_sha`, versión de Scorecard, versión del mapeo) cualquiera reproduce los hallazgos. Cambiar la regla o la tabla de riesgos sube la versión del mapeo y, por D-015, obliga a re-verificar todo el catálogo. No requiere campos nuevos: `engines` ya es una lista de `{name, version}`.

## Decisión 3: idioma del resumen de cada hallazgo

### Opciones

| Opción | Trazabilidad | Ergonomía para el director | Reproducibilidad | Política de idiomas |
|---|---|---|---|---|
| **1. Texto original de Scorecard (inglés)** | **Total:** se puede comprobar contra la salida de Scorecard palabra por palabra | Media | **Total** | Los datos del catálogo no están cubiertos por la política (que trata de docs y README) |
| 2. Traducción automática en el mapeo | Se pierde: el texto ya no coincide con la fuente | Alta | **No:** depende de un servicio o modelo | — |
| 3. Inglés en la evidencia + español en el veredicto, escrito por la persona | Total | Alta donde importa (el juicio) | Total | Coherente: evidencia en la lengua de la herramienta, juicio en la del juez |

### Decisión

**Opción 1 para la evidencia, con la práctica de la 3 para el veredicto:**

- `summary` = `"<Check> (risk <nivel>, score N/10): <reason>"`. `reason` se copia literal de Scorecard. Ejemplo: `"Branch-Protection (risk high, score 8/10): branch protection is not maximal on development and all release branches"`.
- El mapeo **nunca traduce**. La explicación en español va en `verdict.notes`, que escribe la persona (ADR-0003). Si quiere apoyo, el agente puede redactar un borrador de esas notas en el paso del veredicto, nunca en `verification`.
- No se incluye `details` (cambia de orden entre ejecuciones, D-029) ni la URL de documentación (sale del nombre del check y la versión).

## Consecuencias

- El mapeo de producción (`internal/evidence`) implementa estas reglas como **versión de mapeo 1**.
- `docs/verification.md` documenta la regla y la tupla de reproducibilidad.
- `schema.md` no cambia y no hacen falta fixtures nuevos del validador (principio 8). Los tests del mapeo cubren la regla con las salidas reales.

## Condición de supersesión

Reabrir si un veredicto humano descubre un riesgo que Scorecard había marcado como inconcluso (`-1`) en un check Critical/High, o si el volumen de hallazgos de riesgo alto hace que las personas dejen de leerlos.
