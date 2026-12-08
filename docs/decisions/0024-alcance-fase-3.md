# ADR-0024 — Alcance de Fase 3: pulido y preparación para hackathon

- **Estado:** Aceptada, 2026-12-07. Decidido por: **director** (las 9 decisiones de abajo); redactado por el agente por delegación explícita limitada a esta sesión (ADR-0009). **Superada en parte** por [ADR-0026](0026-macos-informativo.md): macOS deja de ser obligatorio (decisión 6, punto 7 y la excepción de macOS del criterio de salida). **Superada en parte** por [ADR-0028](0028-cierre-fase-3.md): criterio del punto 15 (el trial solo se exige si el sandbox puede ejecutar la herramienta). Fase 3 cerrada por ADR-0028.
- **Fecha:** 2026-12-07
- **Cumple:** el criterio de entrada de Fase 3 de [ADR-0023](0023-cierre-fase-2.md): Fase 2 cerrada en los documentos, análisis de brecha leído por el director (2026-12-07) y este ADR de alcance.
- **Desarrolla:** [ADR-0004](0004-mvp-capa-de-exposicion.md) (el plugin de Claude Code forma parte del MVP).

## Contexto

El análisis de brecha audita el flujo `encontrar → agregar → verificar → firmar veredicto → consultar` contra los cuatro criterios del director, en este orden: (1) funciona de extremo a extremo; (2) es serio; (3) gana un hackathon; (4) es descubrible. Conclusiones:

- Firmar el veredicto y consultar el catálogo están a medias.
- El README dice cosas que ya no son ciertas.
- No hay un momento "wow" para una demo.

Las brechas están numeradas del 1 al 22 en ese análisis.

## Decisiones del director (vinculantes)

1. **Fase 3 = pulido + hackathon, en secuencia.**
   - **Primera mitad, pulido:** puntos 1–9 del análisis, más el `decided_by` verificable (decisión 4) y un resumen en inglés de las decisiones (decisión 9).
   - **Segunda mitad, hackathon:** punto 13 (plugin de Claude Code) y punto 15 (más entradas). **No empieza sin aprobación expresa del director.**
2. **Exposición nativa: plugin de Claude Code**, ya incluido en el MVP de ADR-0004. El servidor MCP propio pasa a la Fase 4.
3. **"Encontrar": solo la URL del repositorio** en la Fase 3. La captura desde un vídeo o post pasa a la Fase 4.
4. **"Firmar": `decided_by` verificable.** La CI comprueba que `decided_by` coincide con el autor del PR (o del commit firmado) que introduce el veredicto. El diseño va en su propio ADR.
5. **Escritura automática del catálogo: permitida.** Un workflow puede re-verificar y proponer PRs a partir de las pruebas del sandbox, siempre con el validador como puerta y por PR, nunca con push directo. Este ADR solo concede el permiso; implementarlo no forma parte de los puntos 1–9.
6. **macOS en la CI: sigue siendo obligatorio**, con reintento automático y timeout. No se relaja el check.
7. **Sandbox v1 sin cambios:** sin red. `github-mcp-server` (que necesita red) pasa a la Fase 4.
8. **Overlay de catálogo personal:** Fase 4.
9. **Idioma:** una página en inglés con las decisiones clave. No se traducen los ADRs.

## Fuera de alcance de la Fase 3

Servidor MCP, overlay personal, captura desde vídeo, sandbox con red, especialista MCP, traducción de los ADRs y publicación en npm o PyPI.

## Primera mitad: puntos y criterio de cada uno

Cada punto va en su propio PR, con la CI en verde, y se registra en `progress.md`.

| # | Punto | Criterio de hecho |
|---|---|---|
| 1 | README alineado con el estado real | Ninguna afirmación contradice `main`. Menciona el sandbox, `trials/` y el primer veredicto |
| 2 | Escritura protegida en las zonas sensibles | Toda escritura (Edit **y** Write) en `cmd/trustfold/`, `internal/validator/`, `internal/evidence/` y `scripts/` pide aprobación (`ask`) |
| 3 | Veredicto visible al consultar | `list` y `search` muestran el estado del veredicto, también en `--json`, con tests |
| 4 | Consulta desde cualquier directorio | `list`, `show` y `search` aceptan otro catálogo (`--catalog` o `TRUSTFOLD_CATALOG`), con tests |
| 5 | Comando de veredicto | `/verdict` transcribe un veredicto dictado y reescribe la entrada completa con Write + hook. El agente nunca decide el veredicto |
| 6 | Actualizar entradas existentes | `/add-tool` ya no se detiene si la entrada existe: re-verifica y reescribe la entrada sin tocar el veredicto |
| 7 | macOS en la CI | Reintento automático de los jobs cancelados por falta de runner, con un número de intentos acotado y un timeout. El check sigue siendo obligatorio |
| 8 | Documentación al día | `progress.md` § "Hecho", `docs/verification.md` y `CONTRIBUTING.md` (proponer una prueba en el sandbox, transcribir un veredicto) coherentes con los ADRs |
| 9 | Prueba real tras el PR #10 | Una ejecución de `trial.yml` de `mcp-inspector` en `main` con los mismos `sha256` en los pasos `compare: true`; registro propuesto por PR |
| — | `decided_by` verificable (decisión 4) | ADR propio; un check de la CI que falla si un PR introduce o cambia un veredicto con un `decided_by` distinto de su autor |
| — | Resumen en inglés (decisión 9) | `docs/decisions/summary-en.md`: una página con las decisiones clave |

## Criterio de salida de la Fase 3

1. **Primera mitad:** todos los puntos de la tabla anterior están en `main`, cada uno con la CI en verde. La excepción documentada de macOS solo vale si el reintento automático ya está activo y aun así no consigue runner.
2. **Segunda mitad** (aprobación expresa del director antes de empezar). Criterios propuestos, que se confirman al aprobarla:
   - **Punto 13, plugin:** el plugin de Claude Code se instala desde este repositorio. En un proyecto distinto de TrustFold, un agente consulta el catálogo con él y obtiene la evidencia y el veredicto de una entrada.
   - **Punto 15, más entradas:** al menos una entrada nueva con una prueba reproducible del sandbox y un veredicto humano que pase el check de `decided_by`.
3. La Fase 3 se cierra con un ADR que comprueba esos criterios, como hizo ADR-0023 con la Fase 2.

## Consecuencias

- Las piezas aplazadas (servidor MCP, overlay, captura desde vídeo, sandbox con red, `github-mcp-server`) quedan en la Fase 4, sin alcance todavía.
- La decisión 5 cambia una regla de trabajo: hasta ahora solo el agente principal escribía el catálogo, bajo el hook. Con este ADR también podrá hacerlo un workflow, siempre por PR y con el validador como puerta. El PR que lo implemente necesita su propia revisión de seguridad, porque da permisos de escritura a un workflow.

## Condición de supersesión

- Reabrir si la fecha del hackathon obliga a cambiar el orden de las mitades.
- Reabrir si el plugin no es viable con el formato de plugins de Claude Code de ese momento.
