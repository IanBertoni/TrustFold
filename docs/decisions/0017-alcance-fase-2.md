# ADR-0017 — Alcance de Fase 2: CI, especialista MCP y sandbox para veredictos reproducibles

- **Estado:** **Aceptada con correcciones**, 2026-12-07. Aprobado por: director (delegado en el agente, solo esta sesión, ADR-0009). Redactada como Propuesta en la sesión anterior; las correcciones están en "Correcciones al aprobar", al final. **Superada en parte** por [ADR-0019](0019-especialista-mcp-tras-sandbox.md) (2026-12-07): el orden pasa a ser CI → sandbox → especialista MCP, y `mcp-trust` queda rechazado. **Superada en parte** por [ADR-0023](0023-cierre-fase-2.md) (2026-12-07): Fase 2 cerrada; el especialista MCP pasa a Fase 3, condicionado a un candidato viable. **Superada en parte** por [ADR-0025](0025-decided-by-verificable.md) (2026-12-07): `verdict-author.yml` usa `pull_request_target` sin ejecutar código del PR; el resto de la CI mantiene `push` y `pull_request`.
- **Fecha:** 2026-12-07
- **Depende de:** [ADR-0014](0014-cierre-fase-1-sin-veredicto.md) (criterio de salida: ≥ 1 veredicto humano), [ADR-0008](0008-motores-de-evidencia.md) (especialista MCP en Fase 2 tras un spike), [ADR-0016](0016-comando-de-build.md) (comando de build), [ADR-0004](0004-mvp-capa-de-exposicion.md) (MCP después).

## Objetivo

Cerrar las deudas que impiden que un tercero use y contribuya a TrustFold sin depender de la máquina del director, y habilitar el primer veredicto humano apoyado en evidencia reproducible. Nada entra en la Fase 2 si no cierra una deuda abierta o habilita ese criterio de salida.

## Contexto

- **Deudas que dependen de la Fase 2** (`progress.md`): 3 (un clon sin `core.hooksPath` no valida al commitear), 6 (rendimiento solo medido en Windows), 13 (Bash puede recompilar `bin/trustfold` con un validador debilitado), 20 (ningún veredicto humano) y la señal recurrente "sin análisis específico de MCP" (ADR-0008, D-035).
- `mcp-trust` (`SteveMonsway/mcp-trust`) **clona sin ejecutar** y aplica reglas regex + Semgrep (ADR-0008). Su licencia, su salida JSON y su estabilidad **no están confirmadas**: el spike de ADR-0008 sigue pendiente.
- El entorno del agente no tiene sandbox (ADR-0014), y el director no ejecuta código de terceros fuera de uno.

## Piezas y orden

| # | Pieza | Cierra | Por qué en este orden |
|---|---|---|---|
| 1 | **CI** (GitHub Actions) | Deudas 3, 6, 13 | Es la puerta de todo lo demás: cada cambio posterior (motor nuevo, harness) se valida en un PR desde el código fuente. Es la pieza más barata y no ejecuta código de terceros. |
| 2 | **Especialista MCP** (spike + integración en `verify`) | "Sin análisis específico de MCP" | Es análisis **estático**: no necesita sandbox. Va **antes** del sandbox porque sus hallazgos (p. ej. `BLOCK` por *tool poisoning*) son exactamente lo que una persona debe ver **antes** de ejecutar un servidor MCP, aunque sea aislado. |
| 3 | **Sandbox para veredictos reproducibles** | Deuda 20 (criterio de salida, ADR-0014) | Es la pieza más cara y la única que ejecuta código de terceros. Llega con la CI vigilando los cambios y con la evidencia MCP disponible para decidir qué probar. |

**Cambio respecto a la propuesta anterior (CI → sandbox → MCP):** se invierten 2 y 3. El especialista no depende del sandbox (no ejecuta nada) y su evidencia reduce el riesgo de las pruebas en el sandbox; al revés no hay dependencia. El canal de veredicto por uso real (ADR-0014) sigue abierto en paralelo: si el director lo usa, el criterio de salida puede cumplirse antes de la pieza 3, pero la pieza 3 sigue en alcance para que los veredictos futuros sean reproducibles.

## Criterios de éxito (medibles, por pieza)

### 1. CI

| Criterio | Medida |
|---|---|
| Compila desde el código fuente con el comando de ADR-0016 | Job en verde en `ubuntu-latest`, `macos-latest` y `windows-latest` |
| Ejecuta `go test ./...` y `bin/trustfold validate` | `validate` sobre `catalog/tools` sale con 0 en los 3 SO |
| Test negativo | Un paso copia el catálogo real a un directorio temporal, le añade un fixture inválido de `internal/validator/testdata/` y exige que `validate` salga con **1**; si sale con 0, el job falla |
| Cierra la deuda 3 | La CI valida el catálogo de cada push y PR, con o sin `core.hooksPath` en el clon del autor |
| Cierra la deuda 6 | Binario de ADR-0016, cwd en la raíz del repo, catálogo real, 1 calentamiento excluido y **mediana de 10** de `validate`, `list`, `show`, `search`, impresa por SO en el log del job; **< 100 ms en los tres SO**, y el job falla si no. Si un SO no cumple, se registra y no se relaja el umbral (decisión aparte) |
| Deuda 13 | La CI nunca usa un `bin/` del repositorio: compila en el job. Exigir la CI en verde antes del merge requiere protección de rama (ver "Correcciones al aprobar") |
| Cadena de suministro de la propia CI | Cada `uses:` fijado por SHA de 40 caracteres (comprobable con grep) y registrado en `docs/dependencies.md` antes de añadirlo (principio 7); `permissions: contents: read` a nivel de workflow; solo los disparadores `push` y `pull_request` (nunca `pull_request_target`); ningún secreto usado |

### 2. Especialista MCP

| Criterio | Medida |
|---|---|
| Spike (ADR-0008) con veredicto | Licencia compatible con Apache-2.0 confirmada en el repo; salida JSON (o SARIF) estable en 2 ejecuciones sobre el mismo commit; **ninguna ejecución** del código analizado (verificado leyendo su código y observando procesos). Si cualquiera falla: se descarta y se documenta la alternativa en un ADR |
| Integración | `verify` añade los hallazgos del especialista al bloque `verification` solo para `kind: mcp-server`, con `engines` versionado (D-015). Si cambia `schema.md`: ADR + `schema_version` + fixtures válidos e inválidos por regla (principio 8) |
| Determinismo | Fixtures grabados de 2 servidores reales (incluido `github-mcp-server`) y tests del mapeo, como con Scorecard (ADR-0013) |
| Uso real | `github-mcp-server` re-verificado con el especialista; la entrada pasa `validate` y el hook |

### 3. Sandbox

| Criterio | Medida |
|---|---|
| Aislamiento de red | Salida denegada salvo una lista explícita; un test intenta conectar a un host fuera de la lista y **falla** |
| Aislamiento de disco | Sin montajes del host salvo un directorio de trabajo; el entorno se destruye al terminar, comprobado |
| Reproducibilidad | Cada prueba registra commit SHA de la herramienta, digest de la imagen o VM, comandos y salida; repetirla con el mismo registro da los mismos códigos de salida y la misma salida registrada, salvo marcas de tiempo |
| Criterio de salida (ADR-0014) | **≥ 1 entrada con veredicto humano** distinto de `untested`, escrito por una persona (`decided_by` real), con `notes` que remiten a una prueba registrada en el sandbox **o** al canal por uso real. El agente no decide ni redacta el veredicto |
| Diseño | Tecnología (contenedor o VM) y formato del registro se deciden en su propio ADR antes de implementar; si el registro toca `schema.md`, ADR + fixtures |

## Fuera de alcance de Fase 2

- Servidor MCP propio (ADR-0004 sigue vigente) y empaquetado del plugin de Claude Code: no cierran ninguna deuda abierta. La línea de Fase 2 de `docs/architecture.md` se actualiza en consecuencia.
- Publicación en npm/PyPI o en gestores de paquetes.
- Hosts distintos de `github.com` en `verify` (GitLab, etc.).
- Caché o lotes para `verify` (deuda 14) y escaneo de secretos en campos libres (deuda 12): son deudas reales, pero no bloquean el uso por terceros ni el veredicto; se reevalúan al cerrar la Fase 2.
- Veredictos automáticos o asistidos de cualquier forma (principio 1).
- Nuevas entradas del catálogo como objetivo en sí: solo las que hagan falta para los criterios de arriba.

## Deudas

- **Se cierran:** 3, 6 (CI); 13 en su parte técnica (imponer la CI antes del merge requiere protección de rama, ver "Correcciones al aprobar"); 20 (criterio de salida); "sin análisis específico de MCP" (especialista).
- **Se abren (previstas):** mantenimiento de las acciones de CI fijadas por SHA (actualizaciones manuales); dependencia de un especialista v0.x con un solo mantenedor (riesgo ya señalado en ADR-0008), con condición de salida si se abandona; coste de mantener la imagen o VM del sandbox; tiempo de CI en macOS y Windows.

## Correcciones al aprobar (2026-12-07)

Evaluación previa a la aprobación, punto por punto:

1. **Orden CI → especialista MCP → sandbox: se mantiene.** Coherente con ADR-0008 (`mcp-trust` clona sin ejecutar) y con ADR-0014 (el sandbox habilita el criterio de salida y es la pieza que ejecuta código de terceros). **Matiz añadido:** "no ejecuta" es lo que *declara* `mcp-trust`; si el spike demuestra que ejecuta código del repositorio analizado, la pieza 2 pasa **detrás** del sandbox, sin necesidad de otro ADR.
2. **Criterios ambiguos, corregidos en la tabla de la CI:**
   - "Un PR con una entrada inválida falla la CI, demostrado en PRs de prueba" exigía escribir una entrada inválida en `catalog/`, que el hook bloquea y que `CLAUDE.md` prohíbe sortear. Se sustituye por un **paso negativo dentro del workflow** (catálogo copiado + fixture inválido → `validate` debe salir con 1).
   - "Scorecard sobre este repo no empeora" no tenía línea base. Se sustituye por comprobaciones directas (SHA de 40 caracteres, `permissions`, disparadores, sin secretos).
   - La medida de rendimiento no fijaba el método. Ahora: build de ADR-0016, calentamiento excluido, mediana de 10, y el job falla por encima de 100 ms.
   - Sandbox: "mismo resultado observable" se concreta como mismos códigos de salida y salida registrada, salvo marcas de tiempo.
3. **Deudas 3, 6, 13 y 20:** coinciden con las abiertas en `progress.md`. **Discrepancia en la 13:** su cierre completo exige exigir la CI antes del merge en `main`, y el repositorio es **privado en el plan gratuito**: la API devuelve 403 ("Upgrade to GitHub Pro or make this repository public") tanto para la protección de rama como para los rulesets. La CI cierra la parte técnica (compila desde el código fuente y detecta un validador debilitado en cada push y PR); la parte de *imponerlo* queda como **deuda nueva**, que se resuelve haciendo público el repositorio o con GitHub Pro. Ninguna de las dos está en esta delegación.
4. **Fuera de alcance:** nada de lo excluido hace falta para cerrar 3, 6 o 20. Sobre el plugin: [ADR-0004](0004-mvp-capa-de-exposicion.md) lo incluye en el MVP sin fijar una fase; esta exclusión lo **aplaza**, no lo descarta, y ADR-0004 sigue vigente.

## Condición de supersesión

- Reabrir si el spike del especialista MCP falla y no hay alternativa: la pieza 2 se sustituye o se aplaza con un ADR que cite este.
- Reabrir si el director cumple el criterio de salida por el canal de uso real antes de la pieza 3: decidir si el sandbox sigue en Fase 2 o pasa a la siguiente.
- Reabrir si GitHub Actions deja de ser viable (coste, política) para la CI.
