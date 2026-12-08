# Registro de derivaciones

Protocolo y formato: [`docs/governance.md`](../governance.md). Niveles: [ADR-0009](0009-niveles-de-decision.md). Las entradas no se borran: una decisión posterior las **reemplaza** citándolas.

---

## Dry-run de gobernanza (2026-12-06)

Se derivaron antes de que existiera ADR-0009. Se registran tal como se derivaron. D-008 en adelante resuelven sus partes abiertas.

### D-001: ¿Qué tamaño de catálogo usar para el test de rendimiento del trial de Go?
- 2026-12-06 · Mixta
- Fuentes: ADR-0006 condición 1a ("todos los archivos de `catalog/`, < 100 ms"); ADR-0006 contexto ("un hook lento se desactiva").
- Decisión: el criterio que bloquea es el catálogo real; una medición sintética es informativa y no bloquea.
- Consecuencia: el criterio real se cumpliría casi por defecto con el catálogo vacío.
- **Reemplazada por D-008** (la medición sintética pasa a bloquear).

### D-002: ¿Qué keywords de JSON Schema testear en la capa de capability del trial?
- 2026-12-06 · Derivable
- Fuentes: ADR-0006 condición 1b; ADR-0006 "Dos premisas" (R1–R4, R6 vía `if/then`); `schema.md` (campos y reglas).
- Decisión: dos capas. **Capability**: `$ref`, `oneOf`, `anyOf`, `patternProperties` (JSON-Schema-Test-Suite 2020-12). **Integración**: el schema real de `schema.md`, con `if/then/else`, `required`, `additionalProperties`, `enum`, `const`, `pattern`, tipos con `null`, límites, y `format` date/date-time **en modo aserción**.
- Consecuencia: si falla la capa de integración, se aplica la supersesión 1 de ADR-0006.

### D-003: ¿Qué hacer con `forge verify`?
- 2026-12-06 · Derivable
- Fuentes: ADR-0008 "Alternativas descartadas" y supersesión 4; `CLAUDE.md` ("nunca inventar URLs").
- Decisión: nada en Fase 1; queda como pregunta abierta pasiva. El agente no elige por su cuenta qué "forge" es el bueno.
- Consecuencia: ninguna para Fase 1.

### D-004: ¿Hay que re-aprobar el alcance de Fase 1 tras el commit a04b744?
- 2026-12-06 · Escalable (alcance de fase)
- Fuentes: `CLAUDE.md` Workflow 5; `progress.md` ("pendiente de aprobación final").
- Decisión: sí; ni el trial puede arrancar sin aprobación (instala dependencias).
- **Resuelta por D-008** (aprobación delegada).

### D-005: ¿Qué biblioteca YAML de Go usar?
- 2026-12-06 · Hueco
- Fuentes: `schema.md` (YAML 1.2, sin anclas ni alias); ADR-0006 condición 1c y Razón 5; `CLAUDE.md` principio 5 (sin umbral de "arquitectura").
- Decisión: solo se derivaron criterios. La elección no tenía dueño.
- **Resuelta por D-009** (niveles) **y D-012** (elección).

### D-006: ¿Cómo estructurar los tests del validador de producción?
- 2026-12-06 · Derivable con hueco
- Fuentes: `schema.md` ("si discrepan, el validador es un bug"); ADR-0006 (dependencias mínimas); ADR-0008 (golden solo para Scorecard); `progress.md` (CI en Fase 2).
- Decisión: fixtures válidos e inválidos por regla, el ejemplo de `schema.md` como fixture obligatorio, tests de tabla con stdlib, local + pre-commit.
- **Resuelta por D-013** (principio) **y D-014** (estructura).

### D-007: ¿Qué hacer si Scorecard cambia su API o su formato durante la Fase 1?
- 2026-12-06 · Derivable con hueco menor
- Fuentes: ADR-0008 (versión fijada, golden files, supersesión 2, la CLI y no la API); `schema.md` (ADR si cambia el schema); `verification.md` (re-verificación a 90 días o por cambio de commit).
- Decisión: la versión fijada aísla de cambios; subirla es un cambio deliberado (golden + tabla + `engines[].version`); si la versión fijada deja de funcionar, `failed` y subida forzada.
- **Hueco resuelto por D-015** (re-verificación por cambio de motor).

---

## Resolución delegada (2026-12-06)

El director delega explícitamente en el agente las preguntas abiertas P1–P6 del dry-run.

### D-008: Aprobación del alcance de Fase 1 (P1)
- 2026-12-06 · **Nivel A, aprobado por delegación explícita del director** · Derivable tras la delegación
- Fuentes: `CLAUDE.md` Workflow 5; ADR-0006 condiciones; ADR-0008; D-001, D-002, D-004.
- Decisión: **se aprueba con cambios**, no solo el trial:
  1. **Trial con dos medidas de rendimiento que bloquean** (el director habló de "las dos medidas", así que D-001 queda reemplazada):
     - (a) catálogo real < 100 ms, mediana de 10 ejecuciones, binario incluido. Si `catalog/` está vacío, se usa el ejemplo de `schema.md` como única entrada real.
     - (b) **500 entradas sintéticas < 300 ms**, mismo método. El umbral es el que ADR-0006 proponía originalmente; se mide con el sistema de archivos real (Windows).
  2. El trial corre en la rama `trial/go-jsonschema` y **no se mergea a `main` sin aprobación del director**.
  3. El entregable "validador" incorpora la estructura de tests de D-014 y las reglas que JSON Schema no puede expresar (R4, R5) como código Go.
  4. `CONTRIBUTING.md` incluye la política de dependencias (D-010).
  5. El resto del orden (validador → verify → CLI → 3 entradas) se mantiene. Cada paso arranca solo si el anterior está en `main`.
- Por qué no "solo el trial": el resto del alcance se deriva de ADRs ya aceptados (0004, 0006, 0008). Volver a aprobarlo tras el trial sería una escala sin información nueva. Si el trial falla, el fallback pasa por un ADR de supersesión, que reabre el alcance de todas formas.
- Consecuencia: `CLAUDE.md` Workflow 5 se actualiza: Fase 1 aprobada, trial en curso.

### D-009: E1, niveles de decisión (P2)
- 2026-12-06 · Nivel A delegado · **Aceptada con modificaciones** → [ADR-0009](0009-niveles-de-decision.md)
- Fuentes: dry-run (defecto 2); `CLAUDE.md` principio 5.
- Modificaciones sobre la propuesta del dry-run:
  - Nivel A incluye los cambios que **relajen** `.claude/settings.json`; endurecerlo es Nivel B (principio 3 de `CLAUDE.md`: la separación de roles depende de esos permisos).
  - Las decisiones de Nivel B se registran **antes** de actuar.
  - Se define la **delegación** (puntual, no permanente).
- Consecuencia: P3 y P4 son Nivel B.

### D-010: E2, política de dependencias (P2)
- 2026-12-06 · Nivel A delegado (cambia principios de `CLAUDE.md`) · **Aceptada con modificaciones**
- Fuentes: ADR-0006 Razón 5; ADR-0001 (misión de supply chain).
- Modificación: el dogfooding con `trustfold verify` es **aspiracional** (aún no existe); en Fase 1 la evidencia es manual, con la API de GitHub, y se anota la fecha de la foto.
- Texto: principio nuevo en `CLAUDE.md` + [`docs/dependencies.md`](../dependencies.md).

### D-011: E3, letra frente a propósito (P2)
- 2026-12-06 · Nivel A delegado · **Aceptada con modificaciones**
- Fuentes: dry-run (defecto 3); D-001.
- Modificación: se añade que **convertir** una medición informativa en criterio que bloquea es Nivel A. Esta vez lo resolvió D-008 por delegación.
- Texto: [`governance.md` §3](../governance.md).

### D-012: Biblioteca YAML de Go (P3)
- 2026-12-06 · **Nivel B** (dentro del stack Go de ADR-0006; aplica criterios ya fijados) · Derivable
- Fuentes: D-005 (criterios); `schema.md` (YAML 1.2, sin anclas ni alias); ADR-0006 Razón 5; evidencia de la API de GitHub del 2026-12-06.
- Decisión: **`go.yaml.in/yaml/v4` v4.0.0**. Reserva: `go.yaml.in/yaml/v3` v3.0.6.
  - Mantenida por la organización YAML.
  - Apache-2.0.
  - **Sin dependencias transitivas.**
  - API de nodos para rechazar anclas, alias y claves duplicadas.
  - `gopkg.in/yaml.v3` descartada: su repositorio está **archivado**.
- Consecuencia: registrada en `dependencies.md`; la confirma el trial.

### D-013: E4, fixtures obligatorios (P2)
- 2026-12-06 · Nivel A delegado (principio nuevo) · **Aceptada tal cual**
- Fuentes: `schema.md` ("si discrepan, manda el documento").
- Texto: principio nuevo en `CLAUDE.md`.

### D-014: Estructura de tests del validador de producción (P4)
- 2026-12-06 · **Nivel B** (organización interna de tests; criterios ya derivados en D-006) · Derivable
- Decisión:
  1. `testdata/valid/` y `testdata/invalid/`. Cada fixture inválido se nombra por la regla que rompe (`r1-fulfilled-without-completed.yaml`, `enum-kind.yaml`…) y declara en un comentario de cabecera el error esperado.
  2. El ejemplo de `schema.md` se **extrae del propio documento** en el test (no se copia), así que si el documento cambia, el test lo detecta.
  3. Tests de tabla con `testing` de la stdlib; sin framework de aserciones.
  4. **Test de cobertura de reglas:** una lista de las reglas de `schema.md` (R1–R6 y cada restricción de campo) que falla si alguna regla no tiene fixture inválido.
  5. Golden files solo para el adaptador de Scorecard (ADR-0008).
  6. `go test ./...` en local y en pre-commit; CI en Fase 2.
- Consecuencia: el principio de D-013 se puede comprobar mecánicamente (punto 4).

### D-015: E5, re-verificación por cambio de motor (P5)
- 2026-12-06 · Nivel B (`verification.md` ya marcaba sus umbrales como provisionales; no cambia el contrato) · **Aceptada con modificaciones**
- Fuentes: D-007; ADR-0008 (versión fijada, tabla de mapeo).
- Modificación: el disparador no es solo "versión mayor", sino **cualquier cambio de la versión fijada o de la tabla de mapeo**. Las versiones menores también pueden cambiar cómo se puntúa un check, y como la versión está fijada, los cambios son raros y deliberados.
- Texto: [`verification.md`](../verification.md), sección "Caducidad de la evidencia".

### D-016: E6, ajustes del protocolo y registro (P2, P6)
- 2026-12-06 · Nivel A delegado · **Aceptada con modificaciones**
- Modificación: el registro es **`docs/decisions/derivations.md`** (Markdown, legible en GitHub y enlazable por ancla), no `derivations.log`. Formato e índice en `governance.md` §5.
- Texto: [`docs/governance.md`](../governance.md) completo.

---

## Trial de Fase 1 (2026-12-06)

### D-017: R4 no se puede expresar en JSON Schema
- 2026-12-06 · **Nivel B** (implementación dentro de ADR-0006; no cambia la decisión) · Derivable
- Fuentes: ADR-0006 "Dos premisas" (afirmaba que solo R5 necesita código); `schema.md` R4; resultado del trial (`spikes/go-jsonschema/RESULTS.md`).
- Decisión: R4 (motor de seguridad presente en `engines`) y R5 (id = nombre de archivo, unicidad) se implementan en Go; R1, R2, R3 y R6 en el JSON Schema.
- Consecuencia: la premisa de ADR-0006 era inexacta para R4. **La decisión del ADR no cambia**, así que no hace falta supersesión. Esta entrada corrige el registro.

---

## Resolución delegada post-trial (2026-12-06)

El director delega explícitamente en el agente, **solo para esta sesión** (ADR-0009), las dos decisiones de Nivel A escaladas tras el trial.

### D-018: Merge de `trial/go-jsonschema` a `main`
- 2026-12-06 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)** · Derivable
- Fuentes: ADR-0006 "Condiciones de aprobación"; D-008 (dos medidas de rendimiento que bloquean); `spikes/go-jsonschema/RESULTS.md`.
- Evaluación:
  - Los 4 criterios se cumplen con evidencia reproducible: 55,1 ms < 100; 190,2 ms < 300; suite 251/251; integración sin fallos.
  - **Primera ejecución de un binario recién compilado: 662–727 ms** (3 binarios nuevos; la segunda ejecución vuelve a unos 190–240 ms). Es el análisis de Windows Defender a un ejecutable nuevo: ocurre **una vez por instalación o actualización**, no una vez por commit. Riesgo aceptado, no bloquea. Otros SO no se midieron: se medirán en la CI de Fase 2.
  - **Corrección del fixture `missing-required`: legítima.** En JSON Schema, `required` se evalúa sobre el objeto que contiene la propiedad, así que el error en la raíz (`at '': missing property 'promise'`) es correcto según la especificación. El validador rechazó la entrada; lo que estaba mal era la expectativa del fixture. No enmascara ningún bug.
- Decisión: **merge aprobado**; commit `5b9229f` (`--no-ff`).
- Consecuencia: `spikes/go-jsonschema/` queda en `main` como referencia ejecutable, no como producción.

### D-019: URLs con marcadores (hallazgo 2 del trial)
- 2026-12-06 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)** · Escalable, resuelta → [ADR-0010](0010-urls-verificables.md)
- Fuentes: `schema.md` 0.1.0; hook de `.claude/settings.json`; `governance.md` §1 (prevalece el contrato sobre el hook); principio 8.
- Premisa corregida: el brief hablaba de "3 entradas de ejemplo existentes", pero `catalog/` **no existe** (0 entradas). Lo que se ve afectado es 1 ejemplo en `schema.md`, 19 fixtures del trial y el generador sintético. Nada se rompe sin actualizar a la vez.
- Decisión: opción 4, tipo **U1 "URL verificable"** con una definición cerrada; `schema_version` 0.2.0; el ejemplo pasa a usar datos reales (TrustFold); el hook cita U1 sin "etc."; 3 fixtures nuevos.
- Verificación: tests del trial en verde (4 válidos + 18 inválidos + ejemplo extraído del documento). Rendimiento con 0.2.0: 59,8 ms / 199,3 ms.

---

## Validador de producción (2026-12-06)

El director delega explícitamente en el agente, **solo para esta sesión**, la decisión de Nivel A sobre la letra de ADR-0006.

### D-020: Coherencia schema/validador (letra frente a propósito de ADR-0006)
- 2026-12-06 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)** → [ADR-0011](0011-coherencia-schema-validador.md)
- Fuentes: ADR-0006 (letra "generado" y propósito "no divergencia"); `governance.md` §3; `CLAUDE.md` (regla de supersesión).
- Decisión: opción 4, JSON Schema a mano + tests de coherencia **anclados** en `schema.md` (versión, ejemplo, ids de regla → fixtures, tablas de campos → `properties`/`required`, enums). Supersesión parcial de ADR-0006, anotada en su estado.
- Verificación: prueba de mutación sobre `schema.md` (versión, regla R7 nueva, `name` opcional, enum `extension`): los 4 cambios hacen fallar un test que nombra el ancla; `schema.md` restaurado.

### D-021: El paquete se llama `internal/validator`, no `internal/catalog`
- 2026-12-06 · **Nivel C** (nombre interno)
- Motivo: la regla `deny` `Edit(catalog/**)` de `.claude/settings.json` no está anclada a la raíz y bloquea **cualquier** directorio `catalog/`, también `internal/catalog/`. Renombrar evita tocar permisos.

### D-022: La regla `deny` `Edit(catalog/**)` también bloquea Write: `/add-tool` no puede escribir
- 2026-12-06 · Hallazgo · **Escalable (Nivel A: relajar un `deny`)**, no delegado → pendiente del director
- Evidencia: dos `Write` reales a `catalog/tools/` (una entrada con `<owner>` y un control válido) devolvieron ambos `File is in a directory that is denied by your permission settings`. Las reglas `Edit(...)` cubren todas las herramientas que editan archivos, incluido Write.
- Consecuencia: el diseño de Fase 0 ("Edit denegado, Write permitido bajo hook") **nunca funcionó**. Hoy el agente no puede escribir en el catálogo de ninguna forma permitida; el hook de comando nuevo solo se pudo probar con el payload exacto del protocolo, no en vivo.
- Propuesta: sustituir `Edit(catalog/**)` por (a) quitar el `deny` y (b) bloquear las ediciones parciales de `catalog/` con un hook `PreToolUse` para `Edit`/`MultiEdit` en el mismo binario (exit 2). Así se conserva la intención original ("el hook ve el archivo completo") por un mecanismo que no impide Write.

### D-023: Hooks deterministas
- 2026-12-06 · **Nivel B** (endurecimiento: sustituye un validador por prompt, no determinista, por el binario)
- Claude Code: el hook `PreToolUse(Write)` ejecuta `scripts/hooks/claude-pretooluse.sh` → `bin/trustfold hook claude` (exit 2 bloquea). Sin binario usa `go run`; sin Go, bloquea toda escritura que mencione `catalog` (fail closed).
- Git: `scripts/git-hooks/pre-commit` (versionado; se activa con `git config core.hooksPath scripts/git-hooks`) valida el catálogo **stageado** y avisa, sin bloquear, si `progress.md` no está en el commit.

---

## Revisión de seguridad y resolución delegada de D-022 y README (2026-12-06)

### D-024: Cinco hallazgos de la revisión automática de seguridad del commit `e3873ab`
- 2026-12-06 · **Nivel B** (correcciones de bugs y endurecimiento; nada se relaja) · Derivable
- Hallazgos y correcciones (los cinco eran explotables):
  1. **Fail-open si `filepath.Rel` falla** (otro volumen o ruta no comparable): ahora bloquea si la ruta tiene un componente `catalog`.
  2. **Diferencia de mayúsculas** (`Catalog/tools/x.yaml` en Windows/macOS): comparación sin distinguir mayúsculas; las variantes que no resuelven al mismo archivo se bloquean; el `pre-commit` usa `grep -i`.
  3. **Fallback `go run` con fail-open** (un timeout o fallo de compilación da un código distinto de 2 → no bloquea): se elimina el fallback; cualquier salida distinta de 0 del binario se convierte en 2.
  4. **Binario y validador modificables por el agente**: `ask` para `Edit` en `bin/`, `cmd/trustfold/`, `internal/validator/`, `scripts/hooks/` y `scripts/git-hooks/`. Residual: Bash puede recompilar; la defensa completa es la CI de Fase 2.
  5. **U1 se saltaba con un punto final** (`https://example.com./`): el patrón de hosts reservados acepta el punto final del FQDN. Es una corrección de implementación de U1 cláusula 4, no un cambio de contrato. Fixture `u1-reserved-trailing-dot`.
- **Bug propio encontrado por los tests:** al resolver enlaces solo de la raíz, una raíz con nombre corto 8.3 (del tipo `<NOMBRE~1>`) y un destino aún inexistente divergían, y el hook dejaba pasar la escritura. Ahora ambos lados se resuelven por su ancestro existente más profundo. Hay 16 casos en `cmd/trustfold/main_test.go`.

### D-025: Escritura en `catalog/` (D-022)
- 2026-12-06 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)** → [ADR-0012](0012-escritura-en-catalogo.md)
- Premisa corregida: el brief atribuía el bloqueo a `Read(.env.*)`; la regla responsable era `Edit(catalog/**)`.
- Decisión: se quita el `deny`; el hook (`Write|Edit|MultiEdit`) bloquea las ediciones parciales y valida Write con el binario; el `pre-commit` es la segunda capa.
- Verificación: Write real válido aceptado en vivo; `<owner>`, Edit, MultiEdit y las variantes de mayúsculas, con el payload exacto del protocolo contra el binario real (8/8). **Hook en vivo: pendiente para la siguiente sesión** (Claude Code toma una foto de los hooks al iniciar).

### D-026: Línea de estado y coherencia del README
- 2026-12-06 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)**
- Cambios: estado ("Phase 1 in progress", qué está y qué no); fila del trial (aprobado, en lugar de "depends on"); filas de ADR-0010/0011/0012; layout con `cmd/`, `internal/`, `scripts/` y `spikes/`; sección "Build and validate"; matiz de "nothing enters… without verification" (el schema admite evidencia `pending`, que no puede llevar un veredicto positivo).
- Cada línea revisada contra un ADR aceptado o contra el estado de `main`.

### D-027: Alias de rutas de Windows hacia `catalog/` (revisión de seguridad de `59ded89`)
- 2026-12-06 · **Nivel B** (corrección de seguridad; nada se relaja) · Derivable
- Hallazgo (real): Windows quita los puntos y espacios finales de cada componente y `:` abre streams NTFS, así que `catalog.\`, `catalog \`, `catalog::$INDEX_ALLOCATION\` y los prefijos `\?\` llegan a `catalog\` sin que la comparación de texto lo detecte.
- Corrección, en dos capas: (1) dentro del proyecto se rechaza `:` y los componentes se normalizan como lo hace Windows antes de comparar; `hasCatalogComponent` hace lo mismo para rutas no comparables. (2) **Identidad de archivo:** si algún ancestro existente del destino es el mismo directorio que `<root>/catalog` (`os.SameFile`), la ruta se trata como catálogo, la escriba como la escriba.
- Propiedad verificada (`TestClaudeHookWindowsAliases`, con y sin `catalog/` existente): **el contenido inválido no llega a `catalog/` por ningún alias.** El contenido válido puede pasar cuando el alias resuelve a la ruta canónica: es el mismo archivo y se validó completo.
- No se repone el `deny` que sugería la revisión: bloquea también Write (ADR-0012). En el `pre-commit`, git rechaza esas rutas por su cuenta en Windows (`core.protectNTFS`, activo por defecto) y la comprobación de archivos sueltos exige `catalog/tools/<id>.yaml` exacto.

### D-028: Rutas no absolutas en el hook (revisión de seguridad de `819c5e4`)
- 2026-12-06 · **Nivel B** (corrección de seguridad) · Derivable
- Hallazgo (real, HIGH): en Windows, `\Moved\TrustFold\catalog\tools\x.yaml` (con raíz pero sin unidad) y `D:catalog\…` (relativa a la unidad) no son `IsAbs`. El hook las unía a la raíz del proyecto y comprobaba **otra ruta** (`…\TrustFold\Moved\TrustFold\catalog\…`, fuera del catálogo) mientras la herramienta escribía en el catálogo real: un bypass completo.
- Corrección (fail closed): el hook exige `file_path` absoluta y bloquea cualquier otra. Las herramientas de archivos de Claude Code ya exigen rutas absolutas, así que no hay impacto legítimo. Dos casos nuevos en `TestClaudeHook`.

---

## Trial de Scorecard (2026-12-06)

### D-029: Resultado del trial de Scorecard (rama `trial/scorecard`)
- 2026-12-06 · Nivel B (trial dentro de ADR-0008; el merge a `main` y la integración necesitan aprobación) · Derivable
- Resultado: **viable**. Scorecard v5.7.0 (checksum verificado): 5,8 s / ~35 s / ~39 s por repo según la historia de PRs; ~70 llamadas REST por ejecución. Hostname de la API confirmado: `api.scorecard.dev` (ambos sirven los mismos datos; el README solo cita ese), pero la API no cubre ninguno de los 3 repos, lo que confirma el uso de la CLI. Determinismo: score, `checks[].score` y `reason` idénticos entre ejecuciones; `details` cambia de orden, así que el mapeo no lo usa. El mapeo (`spikes/scorecard/mapping.go`) da bloques idénticos entre ejecuciones y válidos para el validador de producción.
- Pendiente para la integración: fijar el umbral de hallazgos (propuesta: `< 5`, más cualquier vulnerabilidad); decidir si `summary` incluye `reason`.

---

## Resolución delegada post-trial de Scorecard e integración de `verify` (2026-12-06)

El director delega explícitamente en el agente, **solo para esta sesión**: el merge del trial, el umbral de hallazgos y el idioma del resumen.

### D-030: Merge de `trial/scorecard` a `main`
- 2026-12-06 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)** · Derivable
- Evaluación con los criterios de ADR-0008:
  - salidas reproducibles (score, `checks[].score` y `reason` idénticos entre 2 ejecuciones × 3 repos; `details` solo cambia de orden);
  - hostname confirmado (`api.scorecard.dev`);
  - mapeo determinista;
  - versión fijada (v5.7.0, checksum verificado).
- Los 404 de la API son la razón de usar la CLI, no un fallo del trial.
- **Riesgo de tiempo** (5–40 s, según la historia de PRs): aceptable para un comando bajo demanda que avisa de la duración.
- **Rate limit:** ver D-032.
- **Tokens:** no basta con haberlos buscado una vez. Se añadió un test sobre los fixtures (`TestFixturesContainNoTokens`), y el mapeo de producción **rechaza** cualquier salida con un patrón de token y redacta el stderr de Scorecard.
- Decisión: merge `b694f28` (`--no-ff`).

### D-031: Diseño de `trustfold verify`
- 2026-12-06 · **Nivel B** (implementación dentro de ADR-0008/0012/0013)
- **No escribe el catálogo:** imprime el bloque. Mantiene el principio 3 (quien verifica no escribe) y ADR-0012 (las escrituras van por Write + hook). El agente principal ejecuta el binario; el `verifier` revisa la salida en solo lectura.
- **Conciliación con el brief:** el brief pedía `pending` cuando Scorecard falla; ADR-0008 (vinculante, no delegado) dice `failed`. Se cumplen los dos: la entrada **se queda como estaba** (`pending` si es nueva) porque `verify` no escribe, y la salida es un bloque `failed` con aviso y código 1. Si ni siquiera hay hechos de GitHub, no se imprime ningún bloque (código 2). En ningún caso se inventa evidencia: un `failed` no puede respaldar un veredicto positivo (R1, comprobado en vivo).
- **Binario de Scorecard:** antes de ejecutarlo se comprueba su SHA-256, fijado para 6 plataformas. Los hashes se calcularon a partir de los tarballs de la release v5.7.0 tras verificarlos contra `scorecard_checksums.txt`.
- **Hechos de GitHub:** `open_issues` por la búsqueda `type:issue` (el `open_issues_count` de GitHub incluye PRs). `has_tests` y `osi_approved` se **omiten**: lo desconocido no es `false`, y no hay una lista OSI verificada embebida. `contributors_90d` va en `null`.

### D-032: Estrategia de rate limit de `verify`
- 2026-12-06 · **Nivel B**
- Consulta previa de `/rate_limit` (no consume cuota); se niega a arrancar con menos de 150 llamadas restantes e indica la hora de `reset`.
- Sin caché ni lotes en Fase 1 (deuda; caché propuesta por (`repo`, `commit_sha`, versiones)).

---

## README, prueba del hook en vivo y primeras entradas (2026-12-06)

### D-033: Línea de estado del README tras `verify`
- 2026-12-06 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)**
- Cambios: estado (validador + `verify` en `main`; Scorecard v5.7.0 con SHA-256 fijado; 5–60 s y ~77 llamadas por verificación, unas 60–70 verificaciones por hora y token; faltan la CLI de solo lectura y las entradas); fila "Evidence mapping" (ADR-0013); layout con `internal/evidence/`; instrucciones de `verify`.
- Respaldo de cada afirmación: ADR-0008, ADR-0013, D-029, D-031, D-032 y las mediciones en vivo.

### D-034: Prueba del hook en vivo (cierra la deuda 9)
- 2026-12-06 · Verificación
- **Premisa corregida por la evidencia:** se esperaba que esta sesión no tuviera los hooks del proyecto (empezó en una carpeta vacía). Sí los tenía: Claude Code aplicó `.claude/settings.json` durante la sesión.
- Resultados en vivo, con el binario real:
  - Write con `<owner>` → **bloqueado por el hook** (`at '/repo_url' … does not match pattern`); el archivo nunca se creó.
  - Write de una entrada válida → **aceptado**; `validate` → 0 errores.
  - Edit sobre esa entrada → **bloqueado** (`Edit is not allowed in catalog/ … (ADR-0012)`); el archivo no cambió.
- La entrada de prueba se retiró con `rm`. MultiEdit no está disponible como herramienta en esta sesión: queda cubierto por los tests y el payload de protocolo (D-025).

### D-035: Primeras entradas reales (entregable 4, parcial: 2 de 3)
- 2026-12-06 · Ejecución de `/add-tool` (Nivel B; el `curator` aprueba y escribe el agente principal con Write + hook)
- `mcp-inspector` (`modelcontextprotocol/inspector`, `cli`): `verify` → `completed`, score 7,8, 4 hallazgos. `verifier`: coherente. `curator`: aprobada, con la `promise` acotada al texto literal del README (fuera "probar" y "npm"). Señales: licencia `NOASSERTION`, Code-Review 0/10. Commit `0c37cd8`.
- `github-mcp-server` (`github/github-mcp-server`, `mcp-server`): `verify` → `completed`, score 8,6, 4 hallazgos. `verifier`: coherente (`open_issues` 258 frente a 509 en la API: la API cuenta PRs, D-031). `curator`: aprobada sin cambios. Señales: Token-Permissions 0/10; sin análisis específico de MCP (Fase 2). Commit `7fa6de0`.
- `source.platform: direct` en ambas: no se aportó vídeo, y el enum no tiene `curated` (premisa del brief corregida). La `promise` parafrasea el README del propio repo.
- **Entrada 3 no hecha:** requiere un veredicto humano y `CLAUDE.md` prohíbe a un agente ponerlo o ponerlo en nombre de una persona (principio 1 y prohibiciones duras). Además, probar la herramienta exige ejecutar código de terceros en un sandbox que esta sesión no tiene. La delegación de esta sesión solo cubre el README. **Pendiente del director:** probar una herramienta y dictar el veredicto, que el agente registra atribuido a él.
- **Hallazgo de contrato (Nivel A, pendiente del director):** `schema.md` enumera `license.osi_approved` y `quality.has_tests` sin decir si son opcionales; el JSON Schema los trata como opcionales y `verify` los omite a propósito (D-031). No hay contradicción explícita, pero conviene aclararlo en `schema.md`.

---

## Cierre de Fase 1 por delegación (2026-12-06, sesión tras la pausa)

El director delega explícitamente en el agente, **solo para esta sesión**: cómo cerrar la tercera entrada y la ambigüedad de `license.osi_approved`/`has_tests`.

### D-036: Tercera entrada → ADR-0014
- 2026-12-06 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)** → [ADR-0014](0014-cierre-fase-1-sin-veredicto.md)
- Opción 4 (1 + 3): la Fase 1 se cierra con 2 entradas con evidencia y un canal documentado para el veredicto por uso real; "≥ 1 veredicto humano" pasa a criterio de salida de Fase 2. La opción 2 (veredicto delegado con sandbox) se descarta: no hay sandbox seguro en este entorno y rompe el principio 1. La 3 sola no basta: necesita la elección y las palabras del director, que el agente no puede inventar. `CLAUDE.md` intacto; no se escribe ningún veredicto.

### D-037: `osi_approved`/`has_tests` → ADR-0015
- 2026-12-06 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)** → [ADR-0015](0015-evidencia-subcampos-opcionales.md)
- Tablas de evidencia con obligatoriedad explícita y el principio "omitido = no evaluado"; tests de coherencia extendidos a las 6 tablas nuevas (incluido el enum de `severity`); se cierra el límite conocido de ADR-0011. La regla de versionado de `schema.md` queda precisada (SemVer por conjunto de entradas válidas); **sin subida de versión** porque el JSON Schema no cambia.
- Verificación: tests en verde; las 2 entradas validan; prueba de mutación sobre las tablas nuevas (campo obligatorio, campo quitado, campo añadido y enum): las 4 detectadas; `schema.md` restaurado. También se corrigió una ruta obsoleta (`internal/catalog` → `internal/validator`).

### D-038: `CONTRIBUTING.md`
- 2026-12-06 · **Nivel B** (documentación de decisiones ya aceptadas; no cambia la promesa pública)
- Setup (Go, hooks, Scorecard v5.7.0 con checksum, token), `/add-tool`, `verify` y rate limit, veredictos humanos (incluido el canal de ADR-0014), política de dependencias, licencias y qué comprueba cada etapa de un PR. Cada afirmación se revisó contra un ADR o contra `main`. No se enlazó desde el README (sería tocar la promesa pública, que esta delegación no cubre); GitHub lo muestra por su cuenta.

---

## CLI de solo lectura (2026-12-07)

### D-039: `list`, `show`, `search` y su salida `--json`
- 2026-12-07 · **Nivel B** (interfaz pública de la CLI ya decidida en ADR-0004; sin dependencias nuevas, solo la biblioteca estándar)
- **Solo lectura:** los tres subcomandos no abren nada en escritura; un test compara bytes y mtimes de `catalog/` antes y después.
- **Validan antes de mostrar:** cargan el catálogo con el mismo validador que el hook y el `pre-commit`; si una entrada no valida, salen con 1 y no imprimen nada. Un catálogo de confianza no muestra datos que no pasan el contrato.
- **`show <id>`** imprime el archivo YAML tal cual (sin reformatear: lo que está en el catálogo es la fuente). El `id` se busca entre las entradas cargadas, nunca se construye una ruta con él.
- **`--json` estable:** `list`/`search` → array de `{id, name, source_platform, verification_status}`, ordenado por nombre de archivo (= `id`, R5); `show` → la entrada completa como objeto JSON (claves ordenadas). Sin coincidencias → `[]`.
- **`search`:** subcadena sin distinguir mayúsculas sobre `id`, `name`, `promise` y `tags`.
- **Rendimiento** (reloj de pared, proceso incluido, calentamiento + mediana de 10, cronometrado desde un programa Go): build documentado (`go build`, 12,6 MB) **95–99 ms**; build del trial (`-trimpath -ldflags="-s -w"`, 8,7 MB) **77–79 ms**. El trabajo propio es ≈ 9 ms (compilar el schema 4,5 ms + cargar 4,5 ms); el resto es el arranque del proceso, que crece con el tamaño del binario. Pasa el criterio (< 100 ms) en ambos, **sin margen con el build documentado**. Cambiar el comando de build de `CLAUDE.md`/`CONTRIBUTING.md` requiere confirmación: queda como propuesta.

---

## Deudas 21 y 22 y alcance de Fase 2 por delegación (2026-12-07)

El director delega explícitamente en el agente, **solo para esta sesión**: el comando de build (deuda 22), la revisión de seguridad pendiente (deuda 21) y la redacción del alcance de Fase 2 como propuesta.

### D-040: Revisiones de seguridad de `29d5338` y de `aa81b5a..f3ad4e6`
- 2026-12-07 · **Nivel C** (verificación; no cambia nada)
- `29d5338` (CLI): revisión automática del plugin completada, "no security issues found" (log del plugin, 03:00:55).
- `aa81b5a..f3ad4e6`: el hook no revisa commits antiguos, así que se ejecutó `/security-review` apuntando al rango. Sin hallazgos de confianza ≥ 8: el único cambio en Go es `coherence_test.go` (solo test), y el JSON Schema embebido (`catalog.schema.json`), que es lo que aplica el validador en tiempo de ejecución, no cambió en el rango. El resto es Markdown. Deuda 21 cerrada con revisión completa, no solo con la manual.

### D-041: Comando de build → ADR-0016
- 2026-12-07 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)** → [ADR-0016](0016-comando-de-build.md)
- `go build -trimpath -ldflags="-s -w"` como comando único: mediana 71–74 ms (≈ 26 ms de margen) frente a 95–99 ms. Actualizados `CLAUDE.md`, `CONTRIBUTING.md`, `README.md` y el texto de error de los dos hooks (escapando las comillas; la lógica no cambia). Tests en verde con `-trimpath`.

### D-042: Alcance de Fase 2 → ADR-0017 (propuesta)
- 2026-12-07 · **Nivel A, redactado por delegación; queda en estado Propuesta hasta que el director lo apruebe**
- Orden CI → especialista MCP → sandbox (se invierten las dos últimas respecto a la propuesta de la sesión anterior): `mcp-trust` no ejecuta código (ADR-0008), así que no depende del sandbox, y sus hallazgos conviene verlos antes de ejecutar un servidor MCP aislado. Plugin y servidor MCP quedan fuera porque no cierran deudas.

---

## Aprobación de Fase 2 y arranque de la CI por delegación (2026-12-07)

El director delega explícitamente en el agente, **solo para esta sesión**: aprobar o corregir ADR-0017, sincronizar `docs/architecture.md` y arrancar la CI.

### D-043: ADR-0017 aceptado con correcciones
- 2026-12-07 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)** → [ADR-0017](0017-alcance-fase-2.md)
- Se mantiene el orden. Se corrigen 4 criterios ambiguos o imposibles: el PR con una entrada inválida (lo bloquea el hook) pasa a ser un paso negativo dentro del workflow; "Scorecard no empeora" no tenía línea base; la medida de rendimiento no fijaba método; el sandbox no definía "mismo resultado".
- Hallazgo: repositorio **privado en plan gratuito** → la protección de rama y los rulesets devuelven 403. La deuda 13 solo se cierra en su parte técnica; imponer la CI antes del merge es deuda nueva (repo público o GitHub Pro: fuera de esta delegación).
- `docs/architecture.md` sincronizado: estado, `verify`, CLI en `main`, fases y plugin/MCP aplazados.

### D-044: CI de Fase 2 (pieza 1 de ADR-0017)
- 2026-12-07 · **Nivel B** (implementa un alcance ya aceptado; sus dependencias se registraron antes, principio 7)
- `.github/workflows/ci.yml`: matriz ubuntu/macos/windows, `fail-fast: false`; `permissions: contents: read`; disparadores `push` a `main` y `pull_request`; `actions/checkout` v7.0.1 y `actions/setup-go` v7.1.0 fijadas por SHA y registradas en `dependencies.md` en un commit anterior (`55891ea`); un paso comprueba con grep que todo `uses:` lleva un SHA de 40 caracteres.
- Pasos: build de ADR-0016 (`bin/trustfold$(go env GOEXE)`: en Windows, `CreateProcess` añade `.exe` a una ruta sin extensión); `go test`; `validate catalog/tools`; test negativo (cada uno de los 19 fixtures de `testdata/invalid/` se añade a una copia del catálogo real y `validate` debe salir con 1); `TestPerf`.
- `TestPerf` (`cmd/trustfold/perf_test.go`): solo corre con `TRUSTFOLD_PERF_BIN`; calentamiento + mediana de 10 de 7 comandos con cwd en la raíz; falla a ≥ 100 ms. En local se omite.
- Evidencia: PR #1, run 47762499107, verde en los 3 SO. Medianas: ubuntu 12,7–13,6 ms, windows 12,2–13,4, macOS 17,7–26,3. Probado en local: el paso de SHA detecta un `@v4`; el bucle negativo rechaza 19/19, y un fixture válido de control pasa.
- `CONTRIBUTING.md` §7: la CI en la tabla de etapas y la regla "PR + CI verde" para `main`, con la advertencia de que GitHub no la impone (deuda 23).

---

## Repositorio público y spike de `mcp-trust` por delegación (2026-12-07)

El director delega explícitamente en el agente, **solo para esta sesión**: la deuda 23 (visibilidad y protección), la verificación de la CI pendiente y el spike de `mcp-trust`.

- **CI pendiente:** run 47763167428 (merge del PR #2 en `main`): verde en ubuntu, macOS y Windows.

### D-045: Repositorio público → ADR-0018
- 2026-12-07 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)** → [ADR-0018](0018-repositorio-publico.md)
- **Antes** del cambio: escaneo de patrones de secretos y de datos personales sobre `git log -p --all` (29 commits), sin hallazgos (detalle en el ADR). Licencias con el SHA-256 registrado.
- Ejecutado: `gh repo edit IanBertoni/TrustFold --visibility public --accept-visibility-change-consequences` → `PUBLIC`. Protección con `gh api -X PUT …/branches/main/protection`: checks `test (ubuntu-latest)`, `test (macos-latest)` y `test (windows-latest)` con `strict`, PR obligatorio con 0 aprobaciones, `enforce_admins`, sin force push ni borrado.
- **A partir de aquí, todo cambio a `main` pasa por un PR**, incluido este.

### D-046: Spike de `mcp-trust`
- 2026-12-07 · **Nivel B** (evaluación de una dependencia; la consecuencia de Nivel A va en D-047) → [RESULTS.md](../../spikes/mcp-trust/RESULTS.md)
- Solo lectura por API en `fa090d5`. Licencia: Apache-2.0, pasa. No ejecución: pasa por revisión de código (la introspección solo se activa con `--introspect`, y para objetivos reales solo con `--sandbox docker`; el clonado está endurecido). Mantenimiento: **falla** (18 commits en un día, 1 autor, 5 meses sin actividad, sin publicar). Estabilidad y mapeo: no evaluados, porque exigirían instalar su árbol de npm fuera de un sandbox.
- Registrado como candidato rechazado en `dependencies.md`. Sin `testdata/` (no hubo salidas reales).

### D-047: Orden de Fase 2 → ADR-0019
- 2026-12-07 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)** → [ADR-0019](0019-especialista-mcp-tras-sandbox.md)
- CI → sandbox → especialista MCP, con un spike de alternativas (mantenimiento comprobado antes de instalar; lo que no tenga binario con checksum se prueba dentro del sandbox). Se descartan integrarlo igualmente, bifurcarlo (sería un escáner propio, un no-goal) y quitar la pieza sin buscar alternativas. Solo cambian las líneas de estado de ADR-0008 y ADR-0017.

---

## Auditoría de sanitización del repositorio público (2026-12-07)

### D-048: gitleaks, PII, rutas locales y notas internas
- 2026-12-07 · **Nivel B** por delegación explícita del director (solo esta sesión): auditoría y saneamiento hacia delante, **sin reescribir historial**
- **CI previa:** run 47764637864 (merge del PR #3): verde en los 3 SO.
- **gitleaks v8.30.1:** registrado en `dependencies.md` antes de descargarlo; binario oficial `windows_x64` con SHA-256 `d29144de…afc4e` igual al de `gitleaks_8.30.1_checksums.txt`, guardado fuera del repositorio. Comandos: `gitleaks git . --log-opts="--all" --report-format json --redact` → 26 commits escaneados (de 31 en `rev-list --all`; los otros 5 son merges con el diff combinado vacío), **0 hallazgos**. `gitleaks dir .` → **0**. Repetido tras el saneamiento, con el mismo resultado. Los informes se generaron y borraron fuera del repositorio.
- **Contenido actual:** rutas → solo `MARKIN~1`; PII → ningún correo; el único nombre es el usuario de GitHub `IanBertoni`, inherente al repo (propietario, módulo Go, URLs); placeholders → `test-token` (fake de un test), la regex `tokenLike` (código de redacción) y la lista de patrones de ADR-0018: ninguno es un secreto. "director" es un rol de gobernanza (ADR-0009), no un nombre.
- **Saneado:** `derivations.md` (`MARKIN~1` → `<NOMBRE~1>`); `progress.md` ("por el límite de uso" → "porque la sesión se interrumpió"; quitado el detalle de cómo se instaló `gh` y el scope del token).
- **No saneado:** ADR-0018 línea 36 (los ADR aceptados no se reescriben; `CLAUDE.md`) y las trazas del historial (`59ded89`, `fcfe968`, `f3ad4e6`, `c78f96e`). Corrección de un hecho: ADR-0018 dice que `MARKIN~1` "no revela nada más allá del usuario de GitHub", pero no coincide con ese usuario. Deuda 25, para que decida el director.

---

## Deuda 25, diseño del sandbox y deuda 12 por delegación (2026-12-07)

El director delega explícitamente en el agente, **solo para esta sesión**: el tratamiento de las trazas (deuda 25), el ADR de diseño del sandbox (como propuesta) y la deuda 12.

- **CI previa:** run 47765803176 (merge del PR #4, `13af612`): verde en los 3 SO.
- **No comprobado:** si la máquina del director tiene Docker, WSL2 o Hyper-V (la comprobación fue bloqueada por permisos). El diseño del sandbox no depende de ello.

### D-049: Trazas locales → ADR-0020
- 2026-12-07 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)** → [ADR-0020](0020-trazas-locales-aceptadas.md)
- Se aceptan las trazas, sin reescribir historial. La afirmación falsa de ADR-0018 se corrige en un ADR nuevo; de ADR-0018 solo cambia la línea de estado. Se descarta un "addendum" dentro de ADR-0018, porque también sería reescribirlo.

### D-050: Diseño del sandbox → ADR-0021 (Propuesta)
- 2026-12-07 · **Nivel A, redactado por delegación; Propuesta hasta que el director lo apruebe**
- VM desechable de GitHub Actions (`ubuntu-latest`) + contenedor endurecido; dos etapas (obtención sin ejecutar nada / ejecución con `--network none`); canarios con fallo cerrado y un test de configuración debilitada; registro en `trials/` con su propio contrato; veredicto siempre de una persona. Nada implementado ni instalado.

### D-051: Deuda 12 → ADR-0022 (R7, `schema.md` 0.3.0)
- 2026-12-07 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)** → [ADR-0022](0022-r7-credenciales-en-texto-libre.md)
- R7 en Go (`internal/validator`, 12 tipos con prefijo o estructura inequívocos; el error nombra el campo y el tipo, nunca el valor). Coherencia: `TestR7KindsMatchSchemaMd` compara los tipos de `schema.md` con los del código. Fixtures: `invalid/r7-token-in-promise.yaml` (token falso con `gitleaks:allow`) y `valid/r7-prose-mentions-formats.yaml`. Tests unitarios con tokens generados en tiempo de ejecución y falsos positivos en prosa (`task-…`, `git@github.com:…`, `desk-…`).
- Mutación: quitar un tipo de `schema.md` → falla el test de coherencia; desactivar R7 → falla el fixture inválido. Restaurados.
- Migración: `schema_version` 0.3.0 en el JSON Schema, en `schema.md` (y su ejemplo), en los 24 fixtures y en las 2 entradas (Write + hook con el binario recompilado; el diff solo cambia la línea de versión). `bin/trustfold validate`: 2 archivos, 0 errores. `gitleaks dir .`: sin hallazgos.
- Incidencia propia corregida: al editar con un heredoc de Python, `\b` se convirtió en el carácter de retroceso (0x08) en 11 sitios de `validate.go`; se detectó porque los límites de palabra faltaban y se reparó byte a byte. Se comprobó que ningún otro archivo tiene caracteres de control.

---

## Trial de `mcp-inspector`: corrección de la etapa 1 (2026-12-07)

### D-052: `npm ci` de la etapa 1 sin cargar dos veces `/dev/null`
- 2026-12-07 · **Nivel B** (corrige un fallo sin relajar el endurecimiento)
- La primera ejecución de `trial.yml` en `main` (run 47846076360, `311fda9`) falló en la etapa 1 antes de ejecutar nada de la herramienta: npm sale con `double-loading config "/dev/null" as "global", previously loaded as "user"`, porque el PR #7 apuntó `NPM_CONFIG_USERCONFIG` y `NPM_CONFIG_GLOBALCONFIG` al mismo `/dev/null`.
- Corrección: dos rutas distintas e inexistentes dentro del `/tmp` en memoria del contenedor, que está vacío. npm no carga ninguna configuración de usuario ni global, igual que antes. La CI no lo detectó porque no ejecuta `npm ci` (deuda).

---

## `CLAUDE.md` y deuda 26 por delegación (2026-12-07)

### D-053: Etapa 1 compartida y probada en la CI (deuda 26)
- 2026-12-07 · **Nivel B** (endurece: añade un test; no cambia los flags), por delegación explícita del director
- Criterio del director: hacerlo ahora si cabe en una sesión corta. Cabe, así que se hace.
- El bloque de la etapa 1 de `trial.yml` pasa sin cambios a `scripts/sandbox/stage1-npm.sh`, que llaman `trial.yml` y la CI, de modo que los flags no pueden divergir. Se descarta duplicar el `docker run` en `ci.yml`, porque así es como se pierde la sincronía.
- `sandbox-canaries` ejecuta el script sobre `scripts/sandbox/testdata/npm-project` (lockfile v3 sin dependencias: `npm ci` arranca, carga la configuración y termina sin descargar nada) con un `.npmrc` creado en el momento, y comprueba que el `.npmrc` desaparece y que se rechaza un `npm-shrinkwrap.json`. Sin dependencias nuevas: la imagen es la fijada en `run.sh`.
- Límite: el fixture no descarga ningún paquete, así que la descarga real desde el registro solo la ejercita `trial.yml`.

### D-054: `CLAUDE.md` sincronizado con ADR-0021
- 2026-12-07 · **Nivel B**, edición de `CLAUDE.md` delegada explícitamente por el director
- La fila de ADR-0021 pasa de "Propuesta" a "Aceptada con correcciones (por delegación del director)", que es lo que dice el propio ADR. No cambia ninguna otra línea.

---

## Cierre de Fase 2 por delegación (2026-12-07)

### D-055: Cierre de Fase 2 → ADR-0023
- 2026-12-07 · **Nivel A, aprobado por delegación explícita del director (solo esta sesión)** → [ADR-0023](0023-cierre-fase-2.md)
- El criterio de salida de ADR-0014 se cumple con `mcp-inspector` = `partial` (PR #11). El especialista MCP pasa a la Fase 3, condicionado a un candidato viable (deuda 24). La Fase 3 empieza con un análisis de brecha y un ADR de alcance del director; este ADR no fija ese alcance.
- ADR-0017 y ADR-0019: solo cambia su línea de estado. `CLAUDE.md`: fila nueva en la tabla de ADRs (lo exige la propia tabla) y nota en la fila de 0019. `docs/architecture.md` sincronizado.

---

## Fase 3: alcance y pulido (2026-12-07)

El director decide el alcance de la Fase 3 (9 decisiones) y delega la ejecución de la primera mitad sin volver a escalar esas decisiones.

### D-056: Alcance de Fase 3 → ADR-0024
- 2026-12-07 · **Nivel A, decidido por el director**; redactado por delegación → [ADR-0024](0024-alcance-fase-3.md)
- Pulido (puntos 1–9 del análisis de brecha, `decided_by` verificable, resumen en inglés) y después, con aprobación expresa, el hackathon (plugin + más entradas). Fuera de alcance: servidor MCP, overlay, captura desde vídeo, sandbox con red, especialista MCP, traducción de ADRs y publicación en npm o PyPI.

### D-057: Escritura protegida en las zonas sensibles (punto 2)
- 2026-12-07 · **Nivel B** (endurece), punto 2 de ADR-0024
- **Hallazgo:** según la documentación de permisos de Claude Code (code.claude.com/docs/en/permissions, "Read and Edit"), "`Edit` rules apply to all built-in tools that edit files", y una regla `Write(ruta)` "se acepta pero no coincide": se debe usar `Edit(ruta)`. Por tanto, las reglas `ask` `Edit(/cmd/trustfold/**)`, `Edit(/internal/validator/**)` y `Edit(/internal/evidence/**)` ya cubrían Write, y añadir `Write(...)` no habría protegido nada. Una regla `/ruta` en `.claude/settings.json` se ancla en el directorio de trabajo de la sesión, que es la raíz del repositorio.
- **Cambios:**
  - Se quitan las cuatro reglas `Write(...)`, que nunca coincidían; sus equivalentes `Edit(...)` siguen.
  - `Edit(/scripts/hooks/**)` y `Edit(/scripts/git-hooks/**)` pasan a `Edit(/scripts/**)`, que cubre también `scripts/sandbox/`, antes sin protección.
  - La fila de `scripts/` en el mapa de `CLAUDE.md` se ajusta.
- **No comprobado en vivo:** que la edición de `cmd/trustfold/read_test.go` del PR #11 mostrara o no el aviso de `ask`. En modo automático, el aviso puede resolverse sin intervención de la persona.

### D-058: El veredicto, visible en `list` y `search` (punto 3)
- 2026-12-07 · **Nivel B** (amplía la salida de la CLI de D-039 sin quitar nada)
- La fila de `list` y `search` añade `verdict_status` en `--json` y una columna `VERDICT` en texto. Es aditivo: quien lea `--json` y no conozca el campo nuevo no se rompe.
- Test: el veredicto se compara con la propia entrada, no con un literal, para que un veredicto nuevo en el catálogo real no rompa la CI (lección de `TestShow`, PR #11).

### D-059: El catálogo, consultable desde cualquier directorio (punto 4)
- 2026-12-07 · **Nivel B**
- `TRUSTFOLD_CATALOG` fija el catálogo que usan `validate`, `list`, `show`, `search` y `verify` (este último, como valor por defecto de su `--catalog`, que ya existía). Sin la variable, todo sigue igual: `catalog/tools` en el directorio actual.
- Se elige una variable de entorno y no un flag por subcomando porque es una sola función, la puede fijar el plugin de Claude Code (segunda mitad de la Fase 3) y no cambia la sintaxis de los comandos.
- **El hook no usa la variable:** protege el `catalog/` de este proyecto, sea cual sea el entorno.
- Test: con la variable apuntando al catálogo real, `list` funciona desde un directorio temporal. Comprobado también en vivo desde la raíz de la unidad.

### D-060: Comando `/verdict` (punto 5)
- 2026-12-07 · **Nivel B** (comando nuevo en `.claude/commands/`, delegado por el director en ADR-0024)
- Convierte en procedimiento lo que se hizo a mano en el PR #11: leer la entrada, pedir a la persona estado, `notes`, `decided_by` y `decided_at`, comprobar R1, R2, R6 y R7 y la cita del registro del sandbox, confirmar el bloque, reescribir la entrada completa con Write + hook y comprobar que el diff solo toca `verdict`.
- El agente no sugiere el estado ni redacta las `notes`. Avisa de que `decided_by` debe coincidir con el autor del PR (ADR-0025).
- **No probado de extremo a extremo:** probarlo exige un veredicto real, que solo puede dictar una persona. Los pasos son los mismos que funcionaron en el PR #11.

### D-061: `/add-tool` también re-verifica entradas existentes (punto 6)
- 2026-12-07 · **Nivel B**
- Si la entrada ya existe, `/add-tool` pasa a **modo actualización** en lugar de detenerse: vuelve a ejecutar `verify` + `verifier`, sustituye solo el bloque `verification`, muestra las diferencias, pasa por `curator` y reescribe la entrada completa con Write + hook.
- El veredicto **no se toca** en este modo. Si cambia el `commit_sha` y hay un veredicto, se avisa de que se decidió sobre la evidencia anterior, y la persona decide si lo revisa con `/verdict`. Si hay una definición del sandbox, se avisa de que T2 exige actualizar su `commit_sha` en el mismo PR.
- Si `verify` no devuelve bloque (código 2), se conserva la evidencia anterior en lugar de degradarla a `pending`.
- **No probado de extremo a extremo** en esta sesión: re-verificar exige Scorecard v5.7.0 y un token, y cambiaría la evidencia de una entrada con veredicto.

### D-062: Reintento automático de macOS y timeout en la CI (punto 7)
- 2026-12-07 · **Nivel B** (no relaja ningún check; decisión 6 de ADR-0024)
- `.github/workflows/rerun-macos.yml` (`workflow_run` sobre `ci`, `permissions: actions: write`, sin `checkout` ni acciones de terceros) relanza los jobs fallidos **solo** si `test (macos-latest)` se canceló sin ejecutar ningún paso y todos los demás jobs pasaron, que es el patrón de la deuda 27. Como mucho lo hace dos veces (`run_attempt < 3`). Un fallo real (algún paso se ejecutó, u otro job falló) no se reintenta.
- `timeout-minutes: 20` en `test` y `sandbox-canaries`: un job colgado termina en lugar de bloquear el PR.
- La condición se comprobó en local con tres casos: solo macOS sin runner → reintenta; macOS sin runner y otro job fallido → no; macOS con pasos fallidos → no.
- **Límite:** `workflow_run` solo se ejecuta con la versión del workflow que está en `main`, así que el reintento empieza a funcionar después de este merge. En este PR, macOS se gestiona a mano.
- **Seguridad:** el workflow no ejecuta código del repositorio ni de un PR. Solo lee la lista de jobs de la ejecución y llama a la API de reintento con el token del workflow.

### D-063: Documentación al día (punto 8)
- 2026-12-07 · **Nivel B** (la documentación pasa a reflejar decisiones ya tomadas)
- `progress.md` § "Hecho": el hook se describe como lo que es, determinista sobre Write/Edit/MultiEdit y sin `deny` (ADR-0012). Antes decía "provisional, basado en prompt" y "Edit denegado". También se actualizan los comandos, `schema.md` 0.3.0 y los ADRs 0001–0024. La deuda 24 queda fuera del alcance de la Fase 3 (ADR-0024).
- `docs/verification.md`: canalización implementada (ya no "se implementa en Fase 1"), con el sandbox, `/verdict` y el modo actualización de `/add-tool`. El especialista MCP aparece sin candidato y fuera del alcance de la Fase 3.
- `CONTRIBUTING.md`: subsección "Running a tool: sandbox trials" dentro de §3 (proponer, lanzar, registrar y reproducir), `/verdict` en §4, modo actualización de `/add-tool`, `TRUSTFOLD_CATALOG`, y fuera el "in Phase 1". Las secciones **no se renumeran**, porque `derivations.md` y el spike de `mcp-trust` citan §5 y §7.

### D-064: Prueba real de `trial.yml` tras el PR #10 (punto 9)
- 2026-12-07 · **Nivel C** (ejecución de una prueba ya definida, pedida por el director en ADR-0024)
- Run [47895530253](https://github.com/IanBertoni/TrustFold/actions/runs/47895530253) sobre `b030a78`, con la etapa 1 ya en `scripts/sandbox/stage1-npm.sh`. Misma `definition_sha256` (`937b8158…`) y mismo `harness_sha256` (`50f9890d…`) que las ejecuciones 47847406167 y 47847648467. `cli-tools-list` y `cli-tools-call` salen con código 0 y `sha256` idénticos a ambas. 10/10 comprobaciones de aislamiento, `network: none`. `build-cli` (`compare: false`) difiere, como se espera.
- Tercer registro en `trials/mcp-inspector/`; `validate-trials`: 4 archivos, 0 errores.

### D-065: `decided_by` verificable → ADR-0025
- 2026-12-07 · **Nivel A, decidido por el director** (decisión 4 de ADR-0024); diseño por delegación → [ADR-0025](0025-decided-by-verificable.md)
- Opción A: la CI exige que `decided_by` sea el autor del PR en todo veredicto añadido, cambiado o retirado. `trustfold check-verdicts` + job `verdict-author`. No se exige commit firmado, por coste y porque no añade nada mientras `main` solo acepte PRs. `schema.md` no cambia.
- Tests de cada caso. Reproducción del PR #11: pasa con `IanBertoni` y falla con otro autor.
- Al mergear, `verdict-author` se añade a los checks obligatorios de `main` (endurecer, Nivel B).

### D-066: Resumen en inglés de las decisiones clave
- 2026-12-07 · **Nivel B** (decisión 9 de ADR-0024)
- `docs/decisions/summary-en.md`: una página con 12 decisiones (misión, evidencia ≠ veredicto, licencias, Go + JSON Schema, puerta de escritura, motores, R7, `main` protegida, sandbox, primer veredicto, `decided_by` verificable, alcance de la Fase 3), cada una enlazada a su ADR, que sigue siendo la fuente de verdad. Enlazada desde el README. No se traduce ningún ADR.

### D-067: Revisión de seguridad de ADR-0025 antes del merge
- 2026-12-07 · **Nivel B** (endurece; corrige el diseño antes de que llegue a `main`)
- La revisión automática de seguridad del push de `phase3-batch-1` encontró dos problemas:
  1. **El check se validaba a sí mismo.** El job `verdict-author` de `ci.yml` (`pull_request`) compilaba el comprobador y ejecutaba el workflow desde el propio PR, así que un PR podía cambiarlos y pasar. **Corrección:** workflow propio `verdict-author.yml` con `pull_request_target`. El checkout y la compilación salen de `base.sha`; el catálogo del PR se lee solo como datos (`git archive` de `head.sha`); sin secretos y con `contents: read`.
  2. **Se podía sobrescribir un veredicto ajeno** sustituyéndolo por uno propio. **Corrección:** solo quien decidió un veredicto puede cambiarlo o retirarlo.
- Además, el comprobador rechaza entradas que no sean archivos regulares (enlaces simbólicos), porque el catálogo del PR es dato no confiable. Una segunda revisión, tras el push con estas correcciones, señaló que `catalog/tools` o `catalog` también podían ser enlaces simbólicos y hacer que el check leyera otro directorio: ahora ambos tienen que ser directorios reales, con un test.
- Tests nuevos: sustitución por un veredicto propio (rechazada), cambio por su autor (aceptado), enlace simbólico (rechazado; se salta en Windows sin privilegios).
- **No aplicado:** un CODEOWNERS para `.github/workflows/` y `cmd/trustfold/`, como sugería la revisión, porque solo hay un mantenedor. Se reevalúa cuando haya más personas con permiso de merge.

### D-068: Actions policy acotada para `pull_request_target` en `verdict-author.yml`
- 2026-12-08 · **Nivel B, decidido por el director** (no relaja la protección de `main`: `verdict-author` sigue obligatorio; implementa ADR-0025)
- Desde el 2026-12-02 GitHub bloquea por defecto `pull_request_target` en repositorios públicos. En el PR #17, `verdict-author` acabó en `startup_failure` sin jobs ("GitHub restricts `pull_request_target` on public repositories by default. To allow the event trigger, configure an Actions policy.").
- **Corrección:** una Actions policy de repositorio (`POST /repos/IanBertoni/TrustFold/actions/policies`, API `2026-03-10`), `enforcement: active`, limitada con `conditions.workflow_path.include` a `.github/workflows/verdict-author.yml` y una sola regla `restrict_action_events` con `allowed_events: [pull_request_target]`. Los demás workflows siguen con la política por defecto. `verdict-author.yml` no cambia. Creada con id 27208.
- La lista de checks obligatorios de `main` no cambia.

### D-069: Tres entradas nuevas del catálogo; `claude-code` rechazada por el `curator`
- 2026-12-08 · **Nivel C** (flujo `/add-tool` ya definido; herramientas elegidas por el director)
- `playwright-mcp`, `context7` y `mcp-reference-servers`: `verify` (Scorecard v5.7.0 con checksum comprobado + API de GitHub), `verifier` OK en las cuatro, `curator` APRUEBA tres y Write + hook. `verdict: untested`: los veredictos los dicta el director con `/verdict`, en PRs que abra su cuenta (ADR-0025).
- `claude-code` (`anthropics/claude-code`): el `curator` la **RECHAZA**. Es el propio agente, no una herramienta para agentes (ADR-0001). Además, el repositorio no contiene el código de la CLI, así que la evidencia no corresponde a la promesa, y la licencia es propietaria. **No se añade.** Incluirla exige que el director amplíe el alcance de ADR-0001 con un ADR.
- `mcp-reference-servers` es un monorepo: una sola entrada para la colección. Catalogar servidores sueltos del mismo `repo_url` exigiría decidir antes la granularidad.
- `open_issues: 0` en `playwright-mcp` es un dato observado: los issues están activos (951 en total, 0 abiertos).
