# Trial de Scorecard: resultados (2026-12-06)

Objetivo (ADR-0008): antes de integrar, medir el coste por repositorio, grabar salidas reales como fixtures, confirmar el hostname de la API y demostrar que la salida se mapea **de forma determinista** al bloque `verification` de `docs/schema.md`. Código desechable: **no es la integración**.

**Veredicto: VIABLE.** La integración puede seguir el diseño de ADR-0008 sin cambios de contrato.

## Entorno

- OpenSSF Scorecard **v5.7.0** (release del 2026-11-19, commit `d7552fb3…`), binario `scorecard_5.7.0_windows_amd64`, **SHA-256 verificado** contra `scorecard_checksums.txt` de la release (`f050ec52…bea2`).
- El binario pesa **85 MB**: es un requisito de instalación para el usuario de `verify` (ADR-0008 ya lo contempla; el binario no se versiona en este repo).
- Token: el de `gh auth token`, pasado solo como variable de entorno del proceso (`GITHUB_AUTH_TOKEN`), nunca impreso. Escaneo de tokens sobre las salidas grabadas: sin coincidencias.
- Windows 11, AMD Ryzen 5 2600, red doméstica.

## 1. Tiempo por repositorio

`scorecard --repo=github.com/<r> --format=json --show-details`, reloj de pared:

| Repositorio | Perfil | Ejecución 1 | Ejecución 2 | Salida |
|---|---|---|---|---|
| `IanBertoni/TrustFold` | pequeño, historia corta, sin PRs | 5,8 s | 5,8 s | 6,7 KB |
| `yaml/go-yaml` | mediano, historia larga con PRs | 35,8 s | 33,5 s | 8,6 KB |
| `modelcontextprotocol/servers` | grande, monorepo con muchos workflows | 39,2 s | 39,0 s | 27,8 KB |

- El tiempo **no depende del tamaño del código, sino de la historia de PRs y commits**: los checks `Code-Review`, `CI-Tests` y `Maintained` recorren PRs mediante la API.
- **Rate limit de GitHub:** unas 70 llamadas REST por ejecución (425 en 6 ejecuciones) más ~1–2 de GraphQL. Con 5 000/hora por token, el límite práctico ronda las **60–70 verificaciones por hora**. Bien para el uso bajo demanda de ADR-0008; para verificar en lote (D-015, re-verificación tras subir de versión) hay que respetar `reset`.
- Confirma ADR-0008: **los motores no pueden correr en el pre-commit** (5–40 s y dependientes de la red).

## 2. Salidas grabadas (fixtures)

En `testdata/scorecard/`: `<owner>_<repo>.json` (ejecución 1) y `<owner>_<repo>.run2.json` (ejecución 2, mismo commit).

| Fixture | Commit evaluado | Score | Checks |
|---|---|---|---|
| `IanBertoni_TrustFold` | `59ded89c8fcd…` | 2,4 | 18 |
| `yaml_go-yaml` | `f553014c12f6…` | 8,9 | 18 |
| `modelcontextprotocol_servers` | `e849e7cd1967…` | 7,2 | 18 |

Estructura del JSON: `date` (con zona horaria local, p. ej. `-03:00`), `repo{name,commit}`, `scorecard{version,commit}`, `score`, `checks[]{name,score,reason,details,documentation}`, `metadata`.

## 3. Hostname de la API

- `api.scorecard.dev` y `api.securityscorecards.dev` **sirven los mismos datos**. Control con `ossf/scorecard`: misma fecha, commit, score y versión en ambos.
- El README oficial de v5.7.0 **solo cita `api.scorecard.dev`**. Se mantiene la decisión de ADR-0008: usar solo `api.scorecard.dev`.
- **Ninguno de los 3 repos del trial está en el escaneo semanal** (HTTP 404 en ambos hostnames). Refuerza la decisión de ADR-0008 de usar la **CLI**: la API pública no cubre los repos que llegan desde redes sociales.

## 4. Determinismo y mapeo

Comparando las dos ejecuciones sobre el mismo commit:

| Campo | ¿Igual entre ejecuciones? |
|---|---|
| `repo.commit`, `scorecard.version`, `score` | Sí |
| `checks[].score` y `checks[].reason` | Sí (3/3 repos) |
| `checks[].details` | **Mismo contenido, distinto orden** en `Token-Permissions` (go-yaml, servers) y `Pinned-Dependencies` (servers) |
| `date` | No (es la hora de la ejecución) |

**Conclusión:** el mapeo es determinista si (a) **no usa `details`**, o los ordena, y (b) trata `checked_at` como la hora del chequeo.

### Propuesta de mapeo (`mapping.go`, probado)

| Campo del schema | Origen | Regla |
|---|---|---|
| `status` | — | `completed` si Scorecard terminó con código 0 y versión fijada; si no, `failed` (ADR-0008, degradación) |
| `checked_at` | `date` | Convertido a **UTC** (`schema.md`: ISO 8601 UTC) |
| `commit_sha` | `repo.commit` | SHA de 40 hex. La integración exigirá que coincida con el HEAD consultado a GitHub (ADR-0008) |
| `engines[]` | `scorecard.version` | `{name: ossf-scorecard, version: v5.7.0}` + `github-api` en la integración |
| `evidence.security.score` / `score_scale` / `engine` | `score` | Sin reescalar; `"0-10"`; `ossf-scorecard` |
| `evidence.security.findings[]` | `checks[]` | Check con `0 ≤ score < 5`, o `Vulnerabilities < 10` → `{severity: riesgo del check, summary: "<Check>: <reason> (score N/10)"}`; `score = -1` (no concluyente) no genera hallazgo. Ordenados por severidad y luego por texto |
| `severity` | `checks.yaml` de v5.7.0 (`risk:`) | Critical/High/Medium/Low → `critical/high/medium/low`: **coincide 1:1 con el enum del schema** |
| `activity`, `license`, `quality` | API de GitHub | Fuera del trial (ADR-0008); `null` aquí |

Salvaguardas del mapeo:

- **Rechaza** cualquier versión de Scorecard distinta de la fijada.
- **Rechaza** cualquier check que no esté en la tabla de riesgos. Una versión nueva con checks nuevos falla de forma ruidosa (encaja con D-015: subir de versión es deliberado).

### Tests (`mapping_test.go`, en verde)

- `TestMappingIsDeterministic`: ejecución 1 y ejecución 2 dan el mismo bloque (excepto `checked_at`) en los 3 repos. Hallazgos: 10 (TrustFold), 3 (go-yaml), 5 (servers).
- `TestMappedEntryValidates`: el bloque mapeado, dentro de una entrada mínima, **pasa el validador de producción** (schema 0.2.0, R1–R6, U1).
- `TestRefusesOtherVersionsAndUnknownChecks`: v5.8.0 y un check desconocido se rechazan.

Ejemplo real (`yaml/go-yaml`):

```json
{
  "status": "completed",
  "checked_at": "2026-12-06T20:37:38Z",
  "commit_sha": "f553014c12f64e7d9a052885e004f2e80fa3eba2",
  "engines": [{"name": "ossf-scorecard", "version": "v5.7.0"}],
  "evidence": {
    "activity": null, "license": null, "quality": null,
    "security": {
      "score": 8.9, "score_scale": "0-10", "engine": "ossf-scorecard",
      "findings": [
        {"severity": "high",   "summary": "Vulnerabilities: 1 existing vulnerabilities detected (score 9/10)"},
        {"severity": "medium", "summary": "Security-Policy: security policy file not detected (score 0/10)"},
        {"severity": "low",    "summary": "CII-Best-Practices: no effort to earn an OpenSSF best practices badge detected (score 0/10)"}
      ]
    }
  }
}
```

## Decisiones abiertas para la integración

1. **Umbral de hallazgos (`< 5`):** es una propuesta del trial; el umbral de ADR-0008 decía "score < umbral" sin fijar el valor. Fijarlo en la tabla de mapeo versionada.
2. **`reason` en `summary`:** es estable con versión fijada, pero es texto de Scorecard en inglés. Alternativa: solo `"<Check>: score N/10"` más el enlace `documentation.url`.
3. **Dónde vive el binario de Scorecard** para el usuario (85 MB): no se versiona; `verify` debe comprobar la versión y explicar cómo instalarlo (ADR-0008).

## Reproducir

```
export GITHUB_AUTH_TOKEN="$(gh auth token)"
scorecard --repo=github.com/yaml/go-yaml --format=json --show-details > yaml_go-yaml.json
go test ./spikes/scorecard/
```

## Resolución (2026-12-06)

- **Merge aprobado** por delegación (D-030). Fixtures movidos a `internal/evidence/testdata/scorecard/`; el mapeo del trial se sustituye por `internal/evidence` con el umbral y el texto de [ADR-0013](../../docs/decisions/0013-mapeo-scorecard.md). Las dos decisiones abiertas de este informe quedan resueltas allí.
