# ADR-0018 — Repositorio público y `main` protegida por la CI

- **Estado:** Aceptada, 2026-12-07. Aprobado por: agente, por **delegación explícita del director** limitada a esta sesión (ADR-0009). **Superada en parte** por [ADR-0020](0020-trazas-locales-aceptadas.md): corrige la afirmación sobre `MARKIN~1` del paso 1. **Superada en parte** por [ADR-0026](0026-macos-informativo.md): `test (macos-latest)` deja de ser obligatorio.
- **Fecha:** 2026-12-07
- **Origen:** deuda 23 (`progress.md`) y la corrección 3 de [ADR-0017](0017-alcance-fase-2.md). Desarrolla [ADR-0005](0005-renombre-trustfold.md) (About y topics para el descubrimiento) y el principio 6 de `CLAUDE.md`, que daban por hecho un repositorio público.

## Contexto

- El repositorio era **privado en el plan gratuito**. La API devuelve 403 para la protección de rama y los rulesets ("Upgrade to GitHub Pro or make this repository public"), así que la regla "PR + CI verde" de `CONTRIBUTING.md` no se podía imponer.
- En un repositorio privado, los minutos de Actions se cobran contra la cuota gratuita, y macOS cuenta 10×. Una ejecución de la CI (3 SO, ≈ 2 min cada uno) consume del orden de 26 minutos facturables. En un repositorio público, los runners estándar no se cobran.
- La misión es una capa de confianza **abierta**: el catálogo, las decisiones y la evidencia están pensados para que terceros los lean y contribuyan. ADR-0005 y el principio 6 ya definen el About y los topics para el descubrimiento, que no sirven en un repositorio privado.

## Criterios

Alineación con la misión (ADR-0005, principio 6); coste de CI; poder exigir la CI antes del merge; descubrimiento; seguridad (nada sensible en el historial).

## Opciones evaluadas

| Opción | Misión | Coste de CI | Exigir CI | Descubrimiento | Seguridad |
|---|---|---|---|---|---|
| **1. Hacer público el repositorio** | **Alineada** | **0** (runners estándar) | **Sí** | **Sí** | Exige escanear el historial antes |
| 2. GitHub Pro | Neutra | Más cuota, pero macOS sigue a 10× | Sí | No | Sin cambio |
| 3. Restringir disparadores (solo PR) | Neutra | Menor, sigue a 10× | **No** | No | Sin cambio |
| 4. Público + disparadores restringidos | Alineada | 0 | Sí | Sí | Como 1 |

**La 3 sola no resuelve la deuda** (no habilita la protección). **La 4 no aporta nada sobre la 1:** en un repositorio público la CI no cuesta minutos, y el disparador `push` a `main` valida el commit de merge real, que no es idéntico a la cabeza del PR. Se conserva. **La 2** tiene un coste recurrente y deja sin resolver el descubrimiento, que es parte de la misión.

## Decisión

**Opción 1.** Pasos, en este orden:

1. **Escaneo del historial completo** (`git log -p --all`, 29 commits, todas las ramas) **antes** de cambiar la visibilidad. No hay `gitleaks` ni `trufflehog` instalados, así que se usaron patrones con `grep`:
   - Formatos de token: `ghp_`/`gho_`/`ghu_`/`ghs_`/`ghr_`, `github_pat_`, `AKIA`/`ASIA`, `sk-ant-`, `sk-`, `xox?-`, `AIza`, `glpat-`, `npm_`, JWT (`eyJ…`) y bloques `BEGIN … PRIVATE KEY` → **0 coincidencias**.
   - Asignaciones (`password|secret|api_key|token|bearer` = valor de 12 caracteres o más) → **0**.
   - Archivos añadidos alguna vez con nombres sensibles (`.env*`, `*.pem`, `*.key`, `secret`, `credential`, `token`, `id_rsa`, `*.p12`, `*.pfx`, `settings.local.json`) → **0**.
   - Datos personales: autores solo con direcciones `noreply` de GitHub; ningún correo personal; ninguna ruta `C:\Users\…`. Única traza local: el nombre corto `MARKIN~1` en `derivations.md` (D-028, explicación de un bug de rutas 8.3), que no revela nada más allá del usuario de GitHub. Se acepta.
2. **Licencias:** `LICENSE` (Apache-2.0) y `LICENSE-DATA` (CC-BY-4.0) presentes y con el SHA-256 registrado en `progress.md`; cubren la publicación del código y de los datos (ADR-0002, ADR-0007).
3. **Visibilidad:** `gh repo edit IanBertoni/TrustFold --visibility public --accept-visibility-change-consequences`.
4. **Protección de `main`** con `gh api -X PUT repos/IanBertoni/TrustFold/branches/main/protection`:
   - checks obligatorios `test (ubuntu-latest)`, `test (macos-latest)` y `test (windows-latest)`, con la rama al día (`strict`);
   - PR obligatorio, con **0 aprobaciones**: hay un solo mantenedor, y GitHub no deja aprobar el PR propio. La revisión humana sigue siendo la del director al pedir el merge;
   - `enforce_admins: true`: el agente trabaja con el token del director, que es administrador, y sin esto podría saltarse la regla;
   - sin `force push` ni borrado de `main` (refuerza la prohibición de `CLAUDE.md`).

## Consecuencias

- La deuda 23 se cierra, y con ella la parte pendiente de la 13: un validador debilitado en local ya no puede llegar a `main` sin pasar por la CI.
- **Todo cambio a `main` pasa por un PR**, también los del agente y los del director. Un arreglo urgente también necesita la CI en verde, o desactivar la protección a mano (queda registrado en GitHub).
- El código, el catálogo, las decisiones y los logs de la CI pasan a ser públicos. La regla de no meter secretos en el repositorio (`CONTRIBUTING.md`, `.gitignore`, `deny`) pasa de buena práctica a requisito crítico; la deuda 12 (secretos en campos libres) gana prioridad.
- Los PRs de forks ejecutan la CI sin secretos (`pull_request`, `permissions: contents: read`; ADR-0017).

## Condición de supersesión

Reabrir si aparece información que no debe ser pública (en ese caso, volver a privado no basta: hay que rotar lo filtrado), o si GitHub cambia la gratuidad de Actions o de la protección de rama en repositorios públicos.
