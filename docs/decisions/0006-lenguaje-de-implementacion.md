# ADR-0006 — Lenguaje de implementación del validador y la CLI: Go

- **Estado:** Aceptada, 2026-12-06. Aprobado por: director (con condiciones; ver "Condiciones de aprobación"). **Parcialmente superada por [ADR-0011](0011-coherencia-schema-validador.md):** el JSON Schema ya no se *genera* desde `schema.md`; se mantiene a mano y en coherencia mediante tests anclados.
- **Fecha:** 2026-12-06
- **Relacionados:** ADR-0004 (CLI + futuro servidor MCP), ADR-0008 (motores de evidencia)

## Contexto

La Fase 1 necesita dos piezas:

1. **Validador determinista** de `catalog/tools/*.yaml` contra `docs/schema.md`, ejecutado en pre-commit.
2. **CLI de solo lectura** (`list`, `show`, `search`, `validate`, y `verify`, que orquesta motores), distribuida a programadores que llegan desde redes sociales.

Más adelante, la CLI se envolverá como servidor MCP (ADR-0004).

## Dos premisas que se corrigen

- **"Integración nativa con motores" no es un criterio fuerte.** Importar un motor como biblioteca acopla TrustFold a su API interna, que no tiene garantía de estabilidad. El contrato estable es **subprocess + salida JSON + versión fijada**, igual desde cualquier lenguaje (ADR-0008). Por eso pesa poco que un motor esté escrito en Python o TypeScript.
- **El contrato del validador es independiente del lenguaje.** El artefacto principal es un **JSON Schema** (draft 2020-12) generado desde `schema.md`. Las reglas R1–R4 y R6 se expresan con `if/then`; solo R5 (id = nombre de archivo, unicidad) necesita código. Si el lenguaje cambiara, el schema se conserva.

## Criterios

| Criterio | Peso | Por qué |
|---|---|---|
| Latencia del hook pre-commit | Alto | Un hook lento se desactiva |
| Instalación para usuario final | Alto | Llegan desde un vídeo; cada paso extra pierde usuarios |
| Accesibilidad para contribuidores | Medio | Proyecto pequeño; necesita PRs, pero sobre todo de *datos* (YAML), no de código |
| Integración con motores | Bajo | Subprocess + JSON (ver premisa) |
| Madurez de JSON Schema + YAML | Medio | Es el núcleo del validador |
| Coste de mantenimiento | Alto | Mantenimiento por una sola persona |
| Camino al servidor MCP | Medio | ADR-0004 |

## Opciones evaluadas

Las latencias son **órdenes de magnitud de arranque en frío, no medidas en este proyecto**. Se medirán en el spike de Fase 1 (ver Consecuencias).

| Opción | Latencia de arranque | Instalación usuario | Contribuidores | JSON Schema / YAML | Mantenimiento | MCP SDK |
|---|---|---|---|---|---|---|
| **1. Python** | Decenas a cientos de ms (intérprete + imports) | Requiere Python; `pipx`/`uv tool install` lo suavizan, pero en Windows sigue habiendo fricción | Muy alta | Muy madura (`jsonschema`, `fastjsonschema`, `pydantic`) | Medio: entornos virtuales y versiones de Python | SDK oficial maduro |
| **2. TypeScript/Node** | Decenas de ms + carga de módulos | `npx`/`npm i -g`; requiere Node | Muy alta | Madura (`ajv`) | Medio-alto: churn del ecosistema npm, superficie de supply chain grande (irónico para este proyecto) | SDK oficial de referencia |
| **3. Rust** | ~ms, binario único | Binarios precompilados, `cargo install` | Baja: curva alta, compilación lenta | Buena pero menos estándar | Bajo en runtime, alto en contribución | SDK existe; no evaluado |
| **4. Go** | ~ms, binario estático | Un binario por plataforma (descarga, `scoop`, `brew`, `go install`) | Media-alta: lenguaje pequeño, rápido de aprender | Suficiente (bibliotecas de JSON Schema 2020-12 y YAML existentes, **a confirmar en spike**) | Bajo: stdlib amplia, compatibilidad fuerte entre versiones | **SDK oficial `modelcontextprotocol/go-sdk`, estable desde v1.0.0 con garantía de compatibilidad** |
| **5. Deno/Bun compilado** | Bajo | Binario único, pero de decenas de MB (embebe el runtime) | Alta (TypeScript) | `ajv` funciona | Medio: compiladores a binario aún jóvenes y con matices de compatibilidad npm | Usa el SDK de TS |
| **6. Sin lenguaje propio para el validador** (JSON Schema + un hook genérico existente, p. ej. `check-jsonschema` de pre-commit) | Python por debajo | Requiere Python + framework pre-commit | N/A | La del hook | Muy bajo | N/A |

## Decisión

**Go** para el validador y la CLI. El JSON Schema generado es el artefacto canónico de validación y la CLI lo embebe.

## Razones

1. **Instalación:** un binario estático por plataforma, sin runtime. Es lo que más reduce la fricción para quien llega desde un vídeo.
2. **Latencia del hook:** arranque en milisegundos. El coste del hook lo pone el número de archivos, no el runtime.
3. **Coherencia con los motores:** los motores elegidos en ADR-0008 (OpenSSF Scorecard, y OSV-Scanner como reserva) son binarios Go. El usuario ya instala binarios Go, sin un runtime adicional.
4. **Camino a MCP:** existe SDK oficial de Go estable, con garantía de no romper la API (ADR-0004).
5. **Mantenimiento:** dependencias mínimas. Es coherente con un proyecto de supply chain que debe predicar con el ejemplo.

## Alternativas descartadas

- **Python:** el mejor ecosistema de validación y la comunidad más amplia, pero exige un runtime al usuario final y la ventaja de integrar `mcp-trust` desaparece al usar subprocess. Es la **segunda opción**: si el spike de Go falla, se usa Python.
- **TypeScript/Node:** mismo problema de runtime, y el árbol de dependencias de npm es una superficie de ataque difícil de justificar en una herramienta de confianza.
- **Rust:** gana en latencia y tamaño, pero los milisegundos que ahorra frente a Go no compensan el coste para contribuidores en un proyecto de una persona.
- **Deno/Bun compilado:** binario único, pero pesado y con herramientas de compilación jóvenes. No aporta nada sobre Go aparte de TypeScript.
- **Sin lenguaje propio (opción 6):** no cubre R5 ni la CLI, y además exigiría Python. Se acepta **como red temporal**: si la Fase 1 se retrasa, puede sustituir al hook de prompt sin bloquear nada.

## Consecuencias

- **Spike obligatorio al abrir la Fase 1, antes de escribir la CLI.** Sus criterios son los de "Condiciones de aprobación".
- Contribuir **datos** (YAML) no exige saber Go. Contribuir **código** sí.
- Distribución: binarios precompilados en GitHub Releases, con checksums y firma (detalle en un ADR futuro).
- La CLI no implementa motores: los invoca (ADR-0008).

## Condiciones de aprobación (director, 2026-12-06)

**Spike bloqueante de Go + JSON Schema (máximo un día de trabajo).** Ningún código de la CLI antes de superarlo.

Bibliotecas candidatas:

| Candidata | Qué se sabe | Riesgo |
|---|---|---|
| **`github.com/santhosh-tekuri/jsonschema/v6`** (**elegida**) | Su documentación de pkg.go.dev lista draft 2020-12 e incluye los metaschemas y vocabularios de 2020-12 en el código. Releases v6.0.x. | Una página antigua cacheada aún habla de drafts 4/6/7. La conformidad con la Test-Suite es **autodeclarada** y se verifica en el spike |
| `github.com/google/jsonschema-go` (reserva) | Respaldo de Google; según una guía de terceros soporta 2020-12 y draft-07 | Solo fuente secundaria; sin verificar en el repo |
| `github.com/xeipuuv/gojsonschema` (descartada) | Muy usada históricamente | No soporta draft 2020-12 |

**Por qué la elegida:** es la única con soporte de 2020-12 confirmado en su documentación primaria, lleva varias versiones mayores y fue concebida como validador general, no como subproducto de otro proyecto.

**Criterios de éxito (medibles):**

1. Validar **todos los archivos de `catalog/`** en **< 100 ms totales** (arranque del binario incluido), medido con `hyperfine` o equivalente, mediana de 10 ejecuciones.
2. Soporte correcto de `$ref`, `oneOf`/`anyOf` y `patternProperties`: pasan los casos de esas palabras clave del JSON-Schema-Test-Suite (draft 2020-12).
3. Parser YAML que rechace anclas y alias (requisito de `schema.md`).

**Si falla:** probar la reserva (`google/jsonschema-go`) dentro del mismo día. Si también falla, aplicar el fallback de este ADR (Python), con un ADR de supersesión que cite este.

## Condición de supersesión

Reabrir con un ADR que cite este si se cumple cualquiera:

1. El spike demuestra que no hay biblioteca Go fiable para JSON Schema 2020-12 o YAML estricto.
2. Un motor de evidencia imprescindible solo es usable como biblioteca (sin CLI ni salida estable) en otro lenguaje.
3. Tras 6 meses de Fase 1, hay demanda documentada de contribuidores de código (≥ 3 PRs o issues) bloqueados por Go.
