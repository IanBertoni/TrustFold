# Gobernanza: protocolo de derivación

Cómo resuelve el agente una pregunta **antes** de escalarla al director. Niveles de decisión: [ADR-0009](decisions/0009-niveles-de-decision.md). Registro: [`decisions/derivations.md`](decisions/derivations.md).

## 1. Fuentes y precedencia

Se consultan en este orden. Si dos discrepan, manda la de arriba:

1. ADRs **aceptados** (`docs/decisions/`), incluidas sus "Condiciones de aprobación".
2. Principios, prohibiciones y workflow de `CLAUDE.md`.
3. `docs/schema.md` (contrato de datos).
4. Resto de `docs/` (`verification.md`, `architecture.md`, `dependencies.md`, `glossary.md`).
5. `progress.md` (alcance y estado de la fase en curso).
6. Entradas previas de `derivations.md` (Nivel B ya decidido).

Una discrepancia entre fuentes es en sí misma un hallazgo y se registra.

## 2. Clasificación

Cada pregunta se clasifica como una de estas:

- **Derivable:** las fuentes dan la respuesta. Se registra y se actúa.
- **Mixta:** una parte se deriva y otra es Nivel A. Se actúa sobre la parte derivable y se escala el resto.
- **Escalable:** Nivel A (lista cerrada de ADR-0009). Se escala con opciones y, si es posible, con una **enmienda** propuesta (ver 4).
- **Hueco:** ni se deriva ni es claramente Nivel A. Se propone una enmienda; mientras tanto se trata como Nivel A.

No se fuerza una derivación: si la fuente no lo dice, es un hueco.

## 3. Letra frente a propósito

Si cumplir un criterio de un ADR al pie de la letra no sirve al propósito que el propio ADR declara, el agente:

- informa de las dos lecturas;
- **puede** añadir **mediciones informativas** (Nivel B);
- **no puede** añadir criterios nuevos de aprobado/fallo sin Nivel A.

## 4. Enmiendas

Cuando una pregunta revela un hueco, se propone una **regla** (nuevo ADR, principio o sección de doc), no una decisión puntual. Así el director aprueba la regla una vez y no cada caso.

- Toda enmienda a principios, ADRs o al contrato es **Nivel A**. El paso de enmienda no evita escalar, solo es **una forma mejor de escalar**.
- **Mientras una enmienda está pendiente,** el agente sigue con el trabajo que no depende de ella y **no aplica** la enmienda.

## 5. Registro

Formato de cada entrada en [`decisions/derivations.md`](decisions/derivations.md):

```
### D-NNN: <pregunta>
- Fecha · Nivel (A delegado / B) · Clasificación
- Fuentes: <ADR, CLAUDE.md §, schema.md §, …>
- Decisión: <qué>
- Consecuencia: <qué implica>
- Reemplaza: D-MMM (si aplica)
```

`progress.md` **no** recoge derivaciones: solo enlaza las relevantes. Así sigue siendo un tablero.
