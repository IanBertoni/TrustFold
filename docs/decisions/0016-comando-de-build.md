# ADR-0016 — Un solo comando de build: `go build -trimpath -ldflags="-s -w"`

- **Estado:** Aceptada, 2026-12-07. Aprobado por: agente, por **delegación explícita del director** limitada a esta sesión (ADR-0009).
- **Fecha:** 2026-12-07
- **Origen:** deuda 22 de `progress.md` y la medición de [D-039](derivations.md). Cambia la regla de setup de `CLAUDE.md` ("Setup por clon" y la fila de `bin/`).

## Contexto

- El criterio de rendimiento de la CLI y del validador es **< 100 ms** de reloj de pared, proceso incluido (D-008, D-039).
- Con el build documentado (`go build -o bin/trustfold ./cmd/trustfold`, 12,6 MB), `list`/`show`/`search` dan **95–99 ms** de mediana, con máximos de hasta 114 ms: 1–5 ms de margen.
- El trabajo propio del programa es ≈ 9 ms (compilar el schema 4,5 ms + cargar el catálogo 4,5 ms). El resto es el arranque del proceso en Windows, que crece con el tamaño del binario.
- El trial ([RESULTS.md](../../spikes/go-jsonschema/RESULTS.md)) ya midió con `-trimpath -ldflags="-s -w"`: las cifras de referencia del proyecto vienen de ese build, no del documentado.

## Criterios

Margen de rendimiento (objetivo ≥ 20 ms); un solo comando para el contribuidor; coherencia con el trial; coste de mantenimiento.

## Opciones evaluadas

| Opción | Margen | Comandos | Coherencia con el trial | Mantenimiento |
|---|---|---|---|---|
| **1. Cambiar el comando documentado a `go build -trimpath -ldflags="-s -w"`** | **≈ 26 ms** (71–74 ms) | 1 | Sí | 5 menciones a actualizar, una vez |
| 2. Mantener `go build` y añadir un build "release" opcional | 1–5 ms en el build que usa la mayoría | 2 | Parcial | Dos builds; los hooks dependen de cuál se usó |
| 3. Mantener `go build` y aceptar el margen | 1–5 ms | 1 | No | Cualquier dependencia nueva rompe el umbral |
| 4. Script o `Makefile` que encapsule los flags | ≈ 26 ms | 1 (indirecto) | Sí | Un archivo más; en Windows `make` no viene de serie y el script exige `sh` para algo que `go` hace solo |

## Decisión

**Opción 1.** El comando único de build es:

```
go build -trimpath -ldflags="-s -w" -o bin/trustfold ./cmd/trustfold
```

- `-s -w` quita la tabla de símbolos y la información DWARF: el binario pasa de 12,6 MB a 8,7 MB. Los *stack traces* de un `panic` se conservan (Go los genera con `pclntab`, que no se quita); se pierde la depuración con `dlv` sobre ese binario, que el contribuidor puede recompilar sin flags si la necesita.
- `-trimpath` quita las rutas locales del binario: no expone el directorio del usuario y acerca el build a uno reproducible, lo que conviene a una herramienta de cadena de suministro.
- `go test` no cambia: los tests no usan `bin/`.

Se actualizan las 5 menciones: `CLAUDE.md` (fila `bin/` y "Setup por clon"), `CONTRIBUTING.md`, `README.md` y los mensajes de error de `scripts/hooks/claude-pretooluse.sh` y `scripts/git-hooks/pre-commit` (solo el texto que sugiere el comando; la lógica de los hooks no cambia).

## Verificación

- `go test -count=1 -trimpath ./...` en verde; `bin/trustfold validate` → 2 archivos, 0 errores.
- Mediana de 10 (calentamiento excluido, reloj de pared desde un programa Go): `validate` 71,3 ms, `list` 72,4, `list --json` 72,7, `show` 73,4–73,7, `search` 73,5–73,8. Máximos aislados de hasta 101,4 ms (ruido de la máquina), frente a 114 ms con el build anterior.

## Consecuencias

- Margen de ≈ 26 ms sobre el umbral; la deuda 22 se cierra.
- Un clon que ya tenía el binario sin flags sigue funcionando igual (mismo código); solo es más lento hasta recompilar.
- La CI de Fase 2 debe usar este mismo comando para que sus medidas sean comparables.

## Condición de supersesión

Reabrir si el umbral vuelve a quedar con menos de 10 ms de margen con este build, o si la CI de Fase 2 adopta un build reproducible distinto (por ejemplo, con versión inyectada por `-ldflags -X`).
