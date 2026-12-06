# ADR-0002 — Licencia: Apache-2.0

- **Estado:** Aceptada. Parcialmente superada por [ADR-0007](0007-licencia-de-datos.md) (licencia de los datos de `catalog/`).
- **Fecha:** 2026-12-06

## Contexto

Las opciones eran Apache-2.0, MIT o AGPL-3.0. TrustFold aspira a ser infraestructura de confianza que otras personas y otros agentes adopten, integren y, quizá, embeban en productos.

## Opciones

| Licencia | A favor | En contra |
|---|---|---|
| MIT | Máxima simplicidad y adopción | Sin concesión explícita de patentes ni cláusula de terminación por litigio |
| **Apache-2.0** | Permisiva, con **concesión expresa de patentes** y terminación si alguien litiga por patentes; atribución vía `NOTICE`; habitual en tooling de agentes y MCP | Texto más largo; requiere indicar los cambios en los archivos modificados |
| AGPL-3.0 | Obliga a publicar las mejoras hechas en servicios de red | Frena la adopción corporativa e incompatible con muchas políticas internas; choca con el objetivo de ser una capa que otros integren |

## Decisión

**Apache-2.0.** La cláusula de patentes protege a quienes adoptan una herramienta de confianza, y la licencia sigue siendo permisiva para no frenar la integración.

## Consecuencias

- Hay que añadir en la raíz un `LICENSE` con el **texto canónico literal** (desde el selector de licencias de GitHub o desde apache.org; nunca escrito de memoria). **Pendiente**, ver `progress.md`.
- Los datos del catálogo (las entradas) van bajo la misma licencia salvo que un ADR futuro diga otra cosa (pregunta abierta: ¿CC-BY-4.0 para los datos?).
- Las contribuciones se aceptan bajo Apache-2.0 (inbound = outbound), sin CLA por ahora.
