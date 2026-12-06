# Trial Go + JSON Schema: resultados (2026-12-06)

Criterios: ADR-0006 "Condiciones de aprobación" + [D-008](../../docs/decisions/derivations.md). Código desechable: **no es código de producción**.

**Veredicto: PASA las 4 medidas.** Pendiente de aprobación del director para mergear a `main`.

| Medida | Criterio | Resultado | Estado |
|---|---|---|---|
| Rendimiento (a1): catálogo real | < 100 ms | **55,1 ms** (mediana de 10; min 53,5, max 57,6) | PASA |
| Rendimiento (a2): 500 sintéticas | < 300 ms | **190,2 ms** (mediana de 10; min 187,0, max 223,7) | PASA |
| Capability (JSON-Schema-Test-Suite, 2020-12) | 0 fallos | **251/251** | PASA |
| Integración (schema real de `schema.md`) | 0 fallos | **4 válidos aceptados, 15 inválidos rechazados por la causa esperada, ejemplo de `schema.md` válido, cobertura de reglas completa** | PASA |

## Entorno y método

- Go 1.27.4 windows/amd64; AMD Ryzen 5 2600 (12 hilos); Windows 11.
- Binario: `go build -trimpath -ldflags="-s -w"` → **4,57 MB**, sin dependencias de runtime.
- Tiempo = reloj de pared desde PowerShell (`Stopwatch` alrededor de `trial.exe validate <dir>`). **Incluye** el arranque del proceso: es lo que vería el hook pre-commit.
- 1 ejecución de calentamiento excluida, luego 10 medidas. La primera ejecución en frío (caché de disco y antivirus) no se midió aparte.
- **Catálogo real:** `catalog/` aún no existe, así que, según D-008, se usó el ejemplo de `docs/schema.md` como única entrada real (extraído del documento, no copiado).
- **Sintético:** `trial gen <dir> 500` genera 250 entradas `pending` y 250 `completed` con evidencia y veredicto completos.

## Capability: JSON-Schema-Test-Suite

- Commit fijado: `e2a68a15cd490750fd6b95e604e4054d7d978d1f` (`testdata/suite/SUITE_COMMIT`).
- **La suite se reestructuró:** ya no hay `tests/draft2020-12/`. Los tests están en `validation/tests/*.json`, cada caso con un campo `compatibility` y `externalSchemas` en lugar de `remotes/`. El runner implementa el algoritmo de compatibilidad del README de la suite, verificado con su propio test (`TestCompatibleAlgorithm`).

| Archivo | Ejecutados | Pasan | Omitidos (no aplican a 2020-12 o solo anotación) |
|---|---|---|---|
| `ref.json` | 52 | 52 | 0 |
| `oneOf.json` | 27 | 27 | 0 |
| `anyOf.json` | 18 | 18 | 0 |
| `patternProperties.json` | 26 | 26 | 0 |
| `format-date.json` (aserción) | 81 | 81 | 1 |
| `format-date-time.json` (aserción) | 47 | 47 | 17 |

**Control:** sin `AssertFormat()`, la biblioteca acepta `"ayer"` como `date`; con él, lo rechaza (`TestControlFormatIsAnnotationByDefault`). Confirma el riesgo señalado en D-002: en 2020-12 `format` solo es anotación por defecto.

## Integración: fixtures

- **Válidos (4):** `pending`, `completed-fulfilled`, `archived-fulfilled-with-note`, `yaml12-yes-is-string` (`name: yes` llega como string, es decir, semántica YAML 1.2).
- **Inválidos (15)**, cada uno con un `# expect:` que se comprueba contra el mensaje de error: R1, R2, R3 ×2, R4, R5, R6, enum, propiedad adicional, requerido ausente, `format: date`, `format: date-time`, SHA corto, ancla/alias, clave duplicada.

## Hallazgos para la fase de producción

1. **R4 no se puede expresar en JSON Schema** (comprobar que `security.engine` aparece en `engines[].name` es una referencia entre arrays). ADR-0006 afirmaba que solo R5 necesitaba código. En la práctica, **R4 y R5 van en Go** (`crossRules`). No cambia la decisión, pero sí una premisa del ADR. Registrado en D-017.
2. **Discrepancia entre el contrato y el hook (Nivel A, para el director):** `schema.md` no prohíbe formalmente URLs con marcadores (`<owner>`), pero el hook de prompt de Fase 0 sí lo hace. El trial sigue al contrato, y por eso el ejemplo de `schema.md` (`https://github.com/<owner>/<repo>`) valida. Para prohibirlos hace falta un cambio de `schema.md` (ADR + `schema_version`), y entonces el ejemplo tendría que cambiar también.
3. **Errores de `required`** se reportan en el objeto padre (`at '': missing property 'promise'`), no en `/promise`. Mi expectativa inicial en el fixture era errónea; se corrigió el fixture, no el validador. Convención para D-014: un `# expect:` de `required` usa `missing property '<campo>'`.
4. **Árbol de dependencias** del trial: 2 directas + 1 indirecta (`golang.org/x/text`). `regexp2` solo se descarga para los tests de la biblioteca y no está en `go.mod`.

## Reproducir

```
cd spikes/go-jsonschema
go test -count=1 -v ./...
go build -o trial.exe . && ./trial.exe gen ./synthetic 500 && ./trial.exe validate ./synthetic
```

## Resolución posterior (2026-12-06)

- **Merge aprobado** por delegación (D-018), incluida la medición de primera ejecución de un binario nuevo: 662–727 ms, una vez por instalación.
- **Hallazgo 2 resuelto** con [ADR-0010](../../docs/decisions/0010-urls-verificables.md): tipo U1 en `schema.md` 0.2.0; fixtures `url-*` añadidos; con 0.2.0, catálogo real 59,8 ms y 500 sintéticas 199,3 ms.
- **Promoción a producción (D-020–D-023):** los fixtures se movieron a `internal/validator/testdata/` y el test de integración del trial se retiró. El spike conserva el runner de la suite (conformidad de la biblioteca) y el generador sintético (`gen`) que usan las medidas de rendimiento.
