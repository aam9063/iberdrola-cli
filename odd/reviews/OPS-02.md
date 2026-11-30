# Review gate · OPS-02

- **Tarea**: OPS-02 (`odd/tasks/ola-1-nucleo.md`)
- **Rama**: `ib/ops-02-map`
- **Fecha**: 2026-11-30
- **Revisor**: subagente de contexto limpio y solo lectura (`gentle-ai-verify`).
- **Alcance**: `docs/feature-map.md` (nuevo) y el job `security` semanal con sus disparadores en
  `.github/workflows/ci.yml`.

## Hallazgos

1. **Bloqueante · el job `review-report` había desaparecido.** Una edición mía anterior se comió el
   salto de línea entre el comentario del gate y la clave `review-report:`, así que la clave quedó
   dentro del comentario y sus propiedades (`if`, `runs-on`, `steps`) se pegaron al job `check`. Efecto
   triple: `check` se saltaba en `push` y en `schedule` (CI verde sin compilar), el review gate dejaba
   de ejecutarse —la regla dura de §5.1 se quedaba sin dientes— y el job requerido por la política de
   `dev` ya no existía. **Corregido**: la clave vuelve a su línea y su indentación; verificado
   parseando el YAML y listando los tres jobs con su `if` y sus pasos.

   *Lección de procedimiento*: yo mismo había impreso `jobs: ['check', 'security']` y no vi que
   faltaba uno. Un listado no es una comprobación; la comprobación es contar y comparar contra lo que
   debe haber.

2. **Importante · el escaneo de licencias era fail-open.** `go-licenses csv ./... > licences.csv ||
   true` daba por bueno justo el caso que importa: que la herramienta no pueda resolver una licencia.
   **Corregido**: sin `|| true`; un código distinto de cero imprime la salida parcial y falla el job, y
   una tabla vacía también falla (`test -s`), porque una tabla vacía no es un aprobado.

3. **Importante · el mapa se inventaba una tarea y una columna.** Ponía `doctor` y `version` en
   REL-01; `doctor` es de AGENT-01 (§14) y `version` no aparece en el backlog. **Corregido**: `doctor`
   en la fila de AGENT-01, `version` fuera, y `update`/`install.sh` en REL-01, que es donde está.
   Además la tabla ahora dice de dónde sale cada nombre de comando (§5.1) y de dónde la tarea (§14),
   con la regla de qué manda si discrepan.

4. **Menor · faltaba WATCH-02** (`watch service install|uninstall|status`) en una tabla que dice
   reflejar el backlog. **Corregido**: fila añadida.

5. **Menor · el comentario del cron confundía UTC con hora local.** `0 6 * * 1` son las 07:00 de Madrid
   en verano y las 08:00 en invierno, no las 06:00. **Corregido** en el comentario.

6. **Observación · acciones fijadas por etiqueta** (`@v4`, `@v5`) mientras `release.yml` las fija por
   SHA. No se cambia ahora: el job es de solo lectura, sin credenciales y con `permissions: contents:
   read`, y unificar convención es una decisión de toda la CI, no de este PR.

7. **Observación · el trabajo estaba sobre `dev` sin rama.** **Corregido**: rama `ib/ops-02-map` creada
   antes de abrir el PR.

## Lo que el revisor pidió como evidencia, y cómo se dio

- **Sonda del regex de licencias** con filas sembradas: una fila `AGPL-3.0` hace saltar la comprobación,
  `MIT`/`BSD-3-Clause` no, y una tabla vacía falla por `test -s`. Ejecutado y pegado en el PR.
- **El review gate sigue vivo**: este PR se titula con `OPS-02`, así que el job `review-report` tiene
  que exigir este mismo informe y pasar. Es la prueba de que el hallazgo 1 está corregido de verdad.
- **El job `security` no se puede probar en un PR** (solo corre con `schedule` y `workflow_dispatch`),
  así que se lanza a mano con `workflow_dispatch` en cuanto el PR entra en `dev`, y se revisa que la
  tabla de licencias salga **no vacía**.

## Veredicto

**Rechazado en la primera pasada, aprobado tras las correcciones.** El bloqueante era mío y de una
línea, y es el mejor argumento que tiene este proyecto para no fiarse de "el YAML parsea": parseaba,
simplemente describía otro workflow. Las correcciones 1 a 5 están aplicadas en este PR.
