# ADR-0017 — Alcance de Fase 2: CI, especialista MCP y sandbox para veredictos reproducibles

- **Estado:** **Propuesta**, 2026-12-07. Redactada por el agente por delegación del director (solo esta sesión, ADR-0009); **no es vinculante hasta que el director la apruebe** y pase a "Aceptada".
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
| Ejecuta `go test ./...` y `bin/trustfold validate` | Un PR con una entrada inválida (fixture) **falla** la CI; uno válido pasa. Ambos casos demostrados en PRs de prueba |
| Cierra la deuda 3 | La CI valida el catálogo del PR, con o sin `core.hooksPath` en el clon del autor |
| Cierra la deuda 6 | Mediana de 10 de `validate`, `list`, `show`, `search` registrada por SO en el log del job; **< 100 ms en los tres SO** sobre el catálogo real. Si un SO no cumple, se registra y no se relaja el umbral (decisión aparte) |
| Cierra la deuda 13 | La CI nunca usa un `bin/` del repositorio: compila en el job. `main` protegida para exigir la CI en verde antes del merge |
| Cadena de suministro de la propia CI | Acciones de terceros fijadas por SHA completo y registradas en `docs/dependencies.md` (principio 7); `permissions: contents: read` por defecto; ningún secreto en jobs de PRs de forks. Scorecard sobre este repo no empeora en `Pinned-Dependencies` ni en `Token-Permissions` |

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
| Reproducibilidad | Cada prueba registra commit SHA de la herramienta, digest de la imagen o VM, comandos y salida; repetirla con el mismo registro da el mismo resultado observable |
| Criterio de salida (ADR-0014) | **≥ 1 entrada con veredicto humano** distinto de `untested`, escrito por una persona (`decided_by` real), con `notes` que remiten a una prueba registrada en el sandbox **o** al canal por uso real. El agente no decide ni redacta el veredicto |
| Diseño | Tecnología (contenedor o VM) y formato del registro se deciden en su propio ADR antes de implementar; si el registro toca `schema.md`, ADR + fixtures |

## Fuera de alcance de Fase 2

- Servidor MCP propio (ADR-0004 sigue vigente) y empaquetado del plugin de Claude Code: no cierran ninguna deuda abierta. **Si esta propuesta se acepta, se actualiza la línea de Fase 2 de `docs/architecture.md`**, que hoy los menciona.
- Publicación en npm/PyPI o en gestores de paquetes.
- Hosts distintos de `github.com` en `verify` (GitLab, etc.).
- Caché o lotes para `verify` (deuda 14) y escaneo de secretos en campos libres (deuda 12): son deudas reales, pero no bloquean el uso por terceros ni el veredicto; se reevalúan al cerrar la Fase 2.
- Veredictos automáticos o asistidos de cualquier forma (principio 1).
- Nuevas entradas del catálogo como objetivo en sí: solo las que hagan falta para los criterios de arriba.

## Deudas

- **Se cierran:** 3, 6, 13 (CI); 20 (criterio de salida); "sin análisis específico de MCP" (especialista).
- **Se abren (previstas):** mantenimiento de las acciones de CI fijadas por SHA (actualizaciones manuales); dependencia de un especialista v0.x con un solo mantenedor (riesgo ya señalado en ADR-0008), con condición de salida si se abandona; coste de mantener la imagen o VM del sandbox; tiempo de CI en macOS y Windows.

## Condición de supersesión

- Reabrir si el spike del especialista MCP falla y no hay alternativa: la pieza 2 se sustituye o se aplaza con un ADR que cite este.
- Reabrir si el director cumple el criterio de salida por el canal de uso real antes de la pieza 3: decidir si el sandbox sigue en Fase 2 o pasa a la siguiente.
- Reabrir si GitHub Actions deja de ser viable (coste, política) para la CI.
