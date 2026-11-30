# Informes de review (`odd/reviews/`)

Un informe de review es el registro de la pasada de review independiente que
cierra una tarea (AGENTS.md §6.2, RDD). Existe para que los hallazgos — y el
veredicto — sobrevivan a la conversación en la que ocurrió el review, y para
que el CI pueda comprobar mecánicamente que un PR con ID de tarea lleva su
informe.

## La puerta (review gate)

El CI ejecuta `scripts/require_review.sh` en cada pull request
(`.github/workflows/ci.yml`, job `review-report`):

- Si el título del PR no nombra ningún ID de tarea
  (`<PREFIJO>-<número>`, prefijos `H`, `SPIKE`, `OPS`, `CORE`, `ARCH`, `AUTH`,
  `SRC`, `MODEL`, `TAR`, `CMD`, `MCP`, `TUI`, `WATCH`, `STORE`, `AGENT`,
  `EVAL`, `QA`, `REL`, `REF`, `CHORE` — por ejemplo `H-01`, `SPIKE-01`,
  `OPS-02`), la puerta pasa: no todo PR corresponde con una tarea del
  backlog.
- Si nombra un ID de tarea, `odd/reviews/<ID>.md` debe existir, debe contener
  los encabezados exactos `## Hallazgos` y `## Veredicto`, y debe llevar al
  menos 200 bytes de contenido además de esos encabezados. Un informe vacío
  que satisface la puerta es peor que no tener puerta.

La puerta es mecánica a propósito: comprueba estructura, nunca calidad.

## Estructura exigida (AGENTS.md §6.2, en este orden)

1. **Corrección.** ¿El cambio hace lo que dice la tarea, y correctamente?
2. **Credenciales y datos personales.** Nada de secretos ni CUPS, DNI/NIE,
   IBAN, correo o nombre real en código, fixtures, logs o salida.
3. **Solo lectura.** Ninguna llamada escribe en la cuenta de ninguna fuente.
4. **Fidelidad a la fuente y frescura.** Lo que sale corresponde con
   `docs/fuentes.md`; `source`, `fetched_at` y `data_through` presentes.
5. **Contrato JSON, códigos de salida y paridad MCP** (§6.3): nada de campos
   inventados, `null` para lo ausente, un único valor JSON con `--json`, cada
   herramienta MCP devuelve el mismo JSON que su `--json`.
6. **Salida legible y TUI:** ancho (40 a 140 columnas medido en celdas),
   alineación, símbolos de estado, ASCII con `LANG=C`, horas sin dato como
   hueco y no como cero.
7. **Zonas horarias.** Europe/Madrid, con atención a los días de 23 y 25 horas.
8. **Simplicidad.** Sin duplicación ni refactor de oportunidad.
9. **Tests:** qué cubren y qué dejan sin cubrir.
10. **Evidencia de verificación en el binario.** Sin ella, no hay aprobado:
    comandos ejecutados y su salida anonimizada (con
    `scripts/scrub-fixtures.sh`), pegados en el informe.

## Hallazgos: escala de severidad

| Severidad | Significado |
|---|---|
| blocker  | Hay que arreglarlo antes del merge: el cambio está mal, es inseguro o viola una regla dura (§5.1, datos personales, solo lectura, sin red). |
| major    | Defecto real o desviación de contrato que morderá más adelante; arreglar ya o abrir tarea con seguimiento. |
| minor    | Defecto pequeño, de nombre o de claridad; se arregla en la ronda de corrección. |
| nit      | Gusto o pulido; se anota, no bloquea. |

## Reglas

- El informe vive en `odd/reviews/<ID>.md`, uno por tarea, con el nombre del
  ID de tarea (`OPS-02` → `odd/reviews/OPS-02.md`). Nunca se inventa un informe
  de una tarea que no se revisó realmente.
- Hay **una** ronda de corrección. Tras ella el veredicto es final: o los
  hallazgos se atienden o se difieren de forma explícita.
- Los refactores grandes que propone el review no amplían el alcance de la
  tarea: van al backlog como `REF-<n>` (`odd/backlog.md`).
- Se parte de `odd/reviews/_template.md`; los dos encabezados exigidos se
  escriben tal cual, o la puerta fallará.

## Límites conocidos de la puerta

La puerta es mecánica, y estos son los huecos que deja conscientemente. Están
documentados para que nadie confunda pasarla con estar revisado.

- **Un encabezado dentro de un bloque de código cercado satisface la puerta.**
  Un informe cuyo `## Hallazgos` y `## Veredicto` viven dentro de un bloque ```
  pasa, con tal de llevar 200 bytes de texto. Parsear Markdown sin dependencias
  ni complejidad extra no merece la pena aquí: el reviewer firma el informe y
  un humano lo lee.
- **Los enlaces simbólicos se siguen.** `odd/reviews/<ID>.md` apuntando al
  informe de otra tarea pasa. El enlace queda a la vista en el diff, así que el
  coste del hueco es bajo y la alternativa (rechazar symlinks) rompería los
  legítimos.
- **Un título que cita un ID que no le corresponde activa la puerta equivocada.**
  La puerta lee el título; no puede saber qué tarea es de verdad el cambio.
- **El mínimo de 200 bytes cuenta los saltos de línea**, así que una línea de
  199 caracteres pasa. El límite es: `< 200` falla, `== 200` pasa.
- **Los IDs con ceros a la izquierda se verifican literalmente**: un título que
  dice `OPS-2` exige `odd/reviews/OPS-2.md`, no `OPS-02.md`. Falla hacia el
  lado seguro.
- **Nada aquí juzga la calidad.** Un informe completo, honesto y bien
  argumentado y uno completo pero deshonesto se ven iguales para el script.

## Sin revisión real no hay informe

- Escribir el archivo solo para que el CI pase en verde es mentir al
  propietario: la puerta comprueba estructura, la calidad la firma el reviewer
  y la garantiza la evidencia de verificación en el binario. Un informe sin
  revisión real hay que tratarlo como un fallo de proceso, no como un passing
de CI.
