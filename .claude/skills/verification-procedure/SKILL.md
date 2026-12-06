---
name: verification-procedure
description: Procedimiento estándar de TrustFold para reunir evidencia automática sobre un repositorio (actividad, licencia, seguridad, calidad) y volcarla en el bloque `verification` del schema. Úsala al verificar cualquier URL de herramienta para agentes (MCP, plugin, skill).
---

# Procedimiento de verificación (Fase 0: manual y asistido)

Contrato de salida: bloque `verification` de `docs/schema.md`. Modelo: `docs/verification.md`.

> Fase 0: no hay motores integrados. Este procedimiento solo usa metadatos públicos que puedas **consultar de verdad**. En Fase 1 cada paso se sustituirá por un motor (ver los candidatos en `docs/verification.md`) y esta skill se actualizará.

## Pasos

1. **Normalizar la URL.** Quita fragmentos, `/tree/...` y parámetros. Si no es un repositorio (es un vídeo, una landing), detente y pide la URL del repositorio a la persona. No la busques ni la deduzcas.
2. **Confirmar que existe.** Abre la página o `https://api.github.com/repos/<owner>/<repo>`. Si no responde, el informe dice `failed` y por qué.
3. **Fijar el commit.** Obtén el SHA del último commit de la rama por defecto. Sin SHA no hay `completed`.
4. **Actividad.** `pushed_at` / último commit, `archived`, `open_issues_count`. `contributors_90d` solo si lo puedes calcular; si no, `null`.
5. **Licencia.** `license.spdx_id` de la API. Si es `NOASSERTION` o falta, anótalo como señal.
6. **Seguridad.** Fase 0: `security: null` (no hay motor). No inventes un score.
7. **Calidad.** Comprueba la existencia de directorio de tests, workflows de CI, README y última release.
8. **Registrar motores.** En Fase 0, `engines: [{name: "manual-github-api", version: "fase-0"}]` si usaste la API; con eso `status: completed` es aceptable solo si se cumplieron los pasos 2 y 3.

## Prohibido

- Ejecutar código del repositorio, clonarlo para ejecutarlo o instalar sus dependencias.
- Rellenar un campo con un valor plausible pero no observado.
- Opinar sobre si cumple su promesa.
