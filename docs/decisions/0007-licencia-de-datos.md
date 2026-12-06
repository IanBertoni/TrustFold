# ADR-0007 — Licencia de los datos del catálogo: CC-BY-4.0 (`LICENSE-DATA`)

- **Estado:** Aceptada, 2026-12-06. Aprobado por: director.
- **Fecha:** 2026-12-06
- **Supera parcialmente:** ADR-0002, en su consecuencia "los datos del catálogo van bajo la misma licencia salvo que un ADR futuro diga otra cosa". El resto de ADR-0002 (código bajo Apache-2.0) sigue vigente.

## Contexto

El código es Apache-2.0 (ADR-0002). `catalog/` no es software: contiene

- **hechos** (fechas, licencia SPDX, archivado),
- **evidencia** generada por motores,
- **expresión humana**: la paráfrasis de la `promise` y el `verdict` con sus `notes`, que son **opiniones atribuidas**.

La misión es ser una capa de confianza abierta y reutilizable. La propiedad clave es que un veredicto copiado conserve **quién lo emitió y si alguien lo cambió**.

## Criterios

1. Coherencia con "capa de confianza abierta".
2. Reutilización por terceros, incluido uso comercial.
3. Claridad legal para contribuidores.
4. Compatibilidad con el código Apache-2.0.
5. Adecuación a datos: cubre derechos *sui generis* sobre bases de datos (UE) y no solo copyright.
6. Preservación de la procedencia de los veredictos.

## Opciones evaluadas

| Opción | Misión | Reutilización | Claridad | Compat. código | Pensada para datos | Procedencia |
|---|---|---|---|---|---|---|
| **1. CC-BY-4.0** | Alta | Alta (incluso comercial) | Alta; muy conocida | Sin conflicto (ámbitos separados) | Sí; la versión 4.0 cubre derechos *sui generis* | **Exige atribución e indicar si hubo cambios** |
| **2. CC0** | Media | Máxima | Alta | Sin conflicto | Sí | **Ninguna**: un tercero puede alterar veredictos y quitar su origen legalmente |
| **3. MIT** | Media | Alta | Baja: "Software" aplicado a opiniones es ambiguo | Sin conflicto | No; no menciona bases de datos | Solo conservar el aviso, no indicar cambios |
| **4. Apache-2.0 para todo** | Media | Alta | Media: una sola licencia, pero términos de software | Idéntica | No | Exige indicar cambios en *archivos*, mal encaje para registros |
| **5. Dual: CC-BY-4.0 datos + Apache-2.0 código** | Alta | Alta | Alta si el ámbito está escrito | Sin conflicto | Sí | Como la 1 |
| **6. CDLA-Permissive-2.0** | Alta | Máxima | Media: menos conocida | Sin conflicto | Sí, diseñada para datos | Débil: no exige atribución formal |
| **7. CC-BY-SA-4.0 / ODbL** (copyleft de datos) | Media | Baja: el share-alike disuade a integradores | Media | Fricción en productos derivados | Sí (ODbL específica) | Fuerte, pero a costa de la adopción |

Las opciones 1 y 5 son la misma licencia de datos; la 5 explicita la convivencia con el código. La decisión es la 5.

## Decisión

**Licencia dual por ámbito:**

- `catalog/**` → **CC-BY-4.0**, texto oficial en `LICENSE-DATA`.
- Todo lo demás (código, configuración, documentación) → **Apache-2.0**, en `LICENSE`.

`LICENSE-DATA` se descargó sin editar de la fuente canónica `https://creativecommons.org/licenses/by/4.0/legalcode.txt` (18 657 bytes, SHA-256 `9ba9550ad48438d0836ddab3da480b3b69ffa0aac7b7878b5a0039e7ab429411`).

## Razones

1. **Procedencia como requisito de confianza:** CC-BY-4.0 obliga a atribuir y a **indicar si el material fue modificado**. Un veredicto alterado no puede hacerse pasar por el original sin incumplir la licencia. CC0 lo permitiría, y para una capa de confianza eso es un defecto, no una virtud.
2. **Reutilización amplia:** permite uso comercial y no impone share-alike, así que agregadores, directorios y otros agentes pueden integrar el catálogo.
3. **Adecuada para datos:** la versión 4.0 cubre expresamente derechos *sui generis* sobre bases de datos. MIT y Apache no lo hacen.
4. **Veredictos como opinión:** son expresión atribuida (`decided_by`). CC-BY mantiene esa atribución al reutilizarlos y deja claro que son juicios, no hechos garantizados.

## Alternativas descartadas

- **CC0:** máxima difusión, pero rompe la cadena de procedencia de los veredictos.
- **MIT / Apache-2.0 para datos:** términos de software y sin cobertura clara de bases de datos.
- **CDLA-Permissive-2.0:** buena para datos, pero sin atribución obligatoria y menos conocida.
- **CC-BY-SA / ODbL:** el copyleft frena la adopción, contrario a la misión.

## Consecuencias

- Las contribuciones a `catalog/` se aceptan bajo CC-BY-4.0, y al código bajo Apache-2.0 (inbound = outbound). Hay que indicarlo en un `CONTRIBUTING.md` (pendiente).
- El README tiene que explicar ambos ámbitos y la **forma de atribución sugerida** (p. ej. "TrustFold catalog, https://github.com/IanBertoni/TrustFold, CC-BY-4.0").
- **La `promise` debe seguir siendo una paráfrasis**, nunca una transcripción del vídeo o post. El contenido de la fuente pertenece a su autor y no podemos relicenciarlo.
- La evidencia que produzcan los motores la genera TrustFold al ejecutarlos, así que queda bajo CC-BY-4.0. Si algún día se ingieren **datos ya publicados** por un tercero (p. ej. la API pública de Scorecard, que publica bajo CDLA-Permissive-2.0), hay que comprobar antes la compatibilidad. No se ha comprobado en esta sesión.
- ADR-0002 queda marcado "parcialmente superado por ADR-0007".

## Condición de supersesión

Reabrir con un ADR que cite este si:

1. Un consumidor relevante del catálogo (directorio, registro MCP, agente) documenta que la atribución le impide integrarlo. Se evaluaría entonces CC0 o CDLA-Permissive-2.0.
2. Se detecta redistribución de veredictos alterados que la atribución no basta para frenar. Se evaluaría entonces añadir firma criptográfica de entradas; eso es una medida técnica, no un cambio de licencia.
