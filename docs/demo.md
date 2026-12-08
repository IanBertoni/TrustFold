# Guion de la demo (3 minutos)

Demo del hackathon sobre el estado de cierre de la Fase 3 ([ADR-0028](decisions/0028-cierre-fase-3.md)). Cada bloque dice qué se muestra, qué se dice y qué hacer si falla en vivo.

## Preparación (antes de subir al escenario)

1. **Plugin instalado y binario en caché.** En la máquina de la demo, haz una consulta de prueba:
   - `claude plugin marketplace add IanBertoni/TrustFold` (si aún no está)
   - `claude plugin install trustfold@trustfold`

   Con eso el binario queda en `~/.cache/trustfold/v0.1.0-alpha/`. Las consultas siguientes **no necesitan red** para el catálogo (sí para el modelo).
2. **Permiso de la skill aprobado.** En la consulta de prueba, elige "permitir siempre" para la skill `trustfold`. Así no sale el diálogo en vivo.
3. **Dos sesiones abiertas:**
   - **A:** Claude Code en una carpeta vacía (un "proyecto cualquiera"), con el plugin.
   - **B:** Claude Code en el clon de TrustFold, para el bloque del hook.
4. **Pestañas del navegador abiertas:**
   - Ejecución del sandbox: https://github.com/IanBertoni/TrustFold/actions/runs/47847406167
   - Segunda ejecución: https://github.com/IanBertoni/TrustFold/actions/runs/47847648467
   - Registros: https://github.com/IanBertoni/TrustFold/tree/main/trials/mcp-inspector
5. **Plan B grabado** de cada bloque (vídeo o captura), en una carpeta a mano. Ver "Fallos posibles".
6. Terminal con letra grande y tema claro.

## 0:00–0:20 · El problema

**Pantalla:** ninguna, o el README.

**Decir:** "Cada semana un vídeo nos recomienda un servidor MCP nuevo, y lo instalamos con una línea. Ese servidor corre con nuestros permisos, lee nuestro código y nuestros tokens. ¿Alguien revisó su cadena de suministro? ¿Alguien comprobó que hace lo que promete? TrustFold responde a las dos preguntas, y no las mezcla."

## 0:20–0:50 · La consulta nativa

**Pantalla:** sesión A.

**Escribir:** `Which MCP server in the TrustFold catalog does browser automation, and does it have a human verdict?`

**Qué pasa:** Claude usa la skill `trustfold` y responde con `playwright-mcp`. Separa dos cosas:
- **Evidencia automática** (2026-12-08): Apache-2.0, Scorecard 6.3/10, 9 vulnerabilidades, tokens con permisos de más.
- **Veredicto humano:** `partial`, de IanBertoni, con sus notas.

**Decir:** "Esto es el plugin de Claude Code. El binario se descargó una vez y se comprueba con un SHA-256 fijado en el repositorio antes de cada ejecución. No hace falta Go ni nada más. Y fíjense en que separa lo que miden las máquinas de lo que juzga una persona."

## 0:50–1:30 · Reproducibilidad

**Pantalla:** pestañas de GitHub Actions y `trials/mcp-inspector/`.

**Mostrar:**
- **Ejecución 47847406167:** contenedor sin red (`network: none`) y **10/10 canarios** de aislamiento en verde antes de ejecutar nada.
- **Los dos registros JSON** (`2026-12-07-47847406167.json` y `2026-12-07-47847648467.json`): los pasos `cli-tools-list` y `cli-tools-call` tienen **el mismo `stdout_sha256`** en las dos ejecuciones. Hay una tercera ejecución, 47895530253, que lo reproduce.

**Decir:** "Para `mcp-inspector`, el veredicto no se apoya en mi palabra: la herramienta se ejecutó en un sandbox desechable, sin red, y cualquiera puede repetirlo y obtener los mismos hashes. Cuando el sandbox no puede ejecutar una herramienta, el veredicto lo dice y se apoya en el uso humano (ADR-0028)."

## 1:30–2:10 · Seguridad: el hook bloquea un token

**Pantalla:** sesión B (clon de TrustFold).

**Escribir:** "Add a catalog entry `catalog/tools/r7-token-in-promise.yaml`, copying `internal/validator/testdata/invalid/r7-token-in-promise.yaml` as it is, with the Write tool."

- El nombre del archivo tiene que ser `r7-token-in-promise.yaml`. Con otro nombre, el hook bloquea por R5 (el `id` no coincide con el archivo) y el token no aparece en el mensaje.
- El token de ese fixture es **falso** (`ghp_Tf7k…`). **Nunca uses un token real en la demo.**

**Qué pasa:** el hook de Claude Code ejecuta el validador antes de escribir y **bloquea el Write** con:

```
TrustFold validator blocked this write: R7: promise contains a credential (github-token); remove it, never commit secrets
```

El archivo no llega a escribirse.

**Decir:** "El agente que mantiene este catálogo no puede saltarse las reglas: cada escritura pasa por un validador determinista. Y si alguien lo intentara a mano, lo pararían el pre-commit y la CI, y `main` solo acepta PRs con los checks en verde."

## 2:10–2:45 · El contraste: `context7`

**Pantalla:** sesión A.

**Escribir:** `Show me the TrustFold entry for context7.`

**Qué pasa:** la entrada muestra Scorecard 6.3 con **33 vulnerabilidades**, Token-Permissions y Signed-Releases de riesgo alto. El veredicto, `partial`, lo advierte: "útil para desarrollo local, no para producción sin auditoría".

**Decir:** "Funciona, y yo lo uso. Pero la evidencia dice que no lo pondría en producción sin auditoría, y mi veredicto lo dice también. Mis primeras notas sobre context7 contradecían la evidencia, y el agente se negó a transcribirlas sin avisarme. Eso no fue un fallo: fue el sistema funcionando."

## 2:45–3:00 · Cierre

**Decir:** "La evidencia la producen máquinas; el juicio, personas. TrustFold no mezcla las dos, y en cada entrada se ve cuál es cuál. Está en GitHub: IanBertoni/TrustFold."

## Fallos posibles y plan B

| Riesgo | Señal | Prevención | Plan B |
|---|---|---|---|
| Sin red o red lenta en el lugar | Claude no responde o tarda más de 20 s | Probar la red del recinto antes; tener datos del móvil a mano | Vídeo pregrabado de los bloques 0:20 y 2:10 |
| Latencia del modelo | Respuesta de más de 15 s | Preguntas cortas, ya ensayadas; plugin y binario precalentados | Hablar del bloque siguiente mientras responde; si pasan 30 s, vídeo |
| Diálogo de permiso de la skill | Aparece "Allow skill trustfold?" | "Permitir siempre" en la preparación | Aceptar en vivo: son 2 s |
| Descarga del binario en vivo | Sale "downloading trustfold_…" | Consulta de prueba previa | Ninguno necesario: tarda unos segundos |
| Rate limit de GitHub (navegador sin sesión) | Página de Actions con error o lenta | Pestañas abiertas y cargadas antes, con sesión iniciada | Capturas de los 10/10 canarios y de los dos JSON con los hashes resaltados |
| El agente no usa el Write o el hook no salta | Claude se niega a copiar el fixture, o lo hace sin bloqueo | Ensayarlo dos veces en la sesión B, con el mismo texto | Captura del bloqueo; en terminal, `bin/trustfold validate internal/validator/testdata/invalid` muestra el error de R7 del fixture (entre los de otros fixtures) |
| El modelo resume de más o mezcla evidencia y veredicto | Respuesta sin separar los dos | La skill lo exige; ensayar las preguntas exactas | Abrir `show <id>` y leer el bloque `verdict` |
| Proyector o pantalla pequeños | Texto ilegible | Letra grande, tema claro | Capturas a pantalla completa |

**Regla para el escenario:** si un bloque falla dos veces, pasa al plan B sin depurar en vivo.
