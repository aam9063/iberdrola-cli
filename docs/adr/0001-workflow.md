# ADR 0001 — Flujo de trabajo, ramas y harness

- **Estado**: aceptado
- **Fecha**: 2026-11-30
- **Tarea**: H-01, H-02
- **Sustituye**: `docs/ARRANQUE.md` §0.3 y §10.4 (rama por defecto `dev`), por decisión del
  propietario del 2026-11-30 (ver `odd/tasks/ola-0-arranque.md`, S1 y L2)

## Contexto

La Ola 0 fija dos cosas antes de que exista una línea de código: con qué herramientas se trabaja de
verdad (no las que el documento suponía) y qué frontera hay entre lo que escribe el agente y lo que
escribe una persona. `docs/ARRANQUE.md` §10.4 describe un flujo heredado de trafico-cli, pero deja
dos huecos: la rama por defecto y el momento en que las reglas de protección pueden exigir checks que
todavía no existen.

## Decisión

### Ramas

| Rama | Quién escribe | Regla |
|---|---|---|
| `main` | solo una persona | **Rama por defecto** y de releases (`v0.x.y`). Protegida. El agente nunca pushea ni mergea aquí. |
| `dev` | el agente, vía PR | Integración. Todo el trabajo aterriza aquí primero. |
| `ib/<id>-<slug>` | el agente | Una tarea del backlog por rama, nacida de `dev`. |
| `fix/<slug>` | el agente | Corrección puntual sin ID de tarea. |

`main` es la rama por defecto por decisión explícita del propietario, aunque `ARRANQUE.md` diga
`dev`. Consecuencia operativa que hay que respetar: **todo PR del agente se abre con `--base dev` de
forma explícita**, porque el valor por defecto de GitHub ahora apunta a `main` y un `gh pr create`
sin `--base` se saltaría el flujo. `dev` no se mergea a `main` sin decisión humana; el cierre de una
ola es el momento natural para proponerlo, no para ejecutarlo.

Ciclo por tarea:

1. `git checkout dev && git pull --ff-only` antes de crear la rama.
2. Commits en unidades revisables (~400 líneas cambiadas), con tests y documentación junto al
   comportamiento.
3. `git rebase dev` si `dev` avanzó.
4. `git push -u origin ib/<id>-<slug>` y `gh pr create --base dev`.
5. Merge con `gh pr merge --rebase --delete-branch`, solo con el CI en verde y el informe de review
   gate presente (§6.2 de `AGENTS.md`).
6. La rama se borra: no se dejan ramas muertas.

### Reglas de protección

Aplicadas el 2026-11-30 sobre `main` y `dev`:

- Se exige pull request: sin push directo y sin borrado de la rama.
- Sin force-push (`allow_force_pushes: false`).
- `enforce_admins: false`: el propietario conserva la llave de `main`, que es justo la frontera que
  este ADR define.
- **Sin checks obligatorios todavía.** `check` y `review-report` no existen hasta OPS-01; exigir un
  check que nunca reporta deja todos los PR bloqueados para siempre. Se activan en el mismo PR que
  crea el workflow: `check` en `main` y `dev`, `review-report` además en `dev` (§12 del arranque).

### Idioma de los artefactos

- **Documentación** (`docs/`, `odd/`, ADR, `AGENTS.md`): español.
- **Código, comentarios, nombres de tests, mensajes de commit, mensajes de error y claves JSON**:
  inglés.
- **Salida legible de la CLI y de la TUI**: español, hora de Madrid.
- **`README.md`**: inglés.

### Harness verificado (2026-11-30, Windows 11, Git Bash)

| Pieza | Versión | Nota |
|---|---|---|
| Pi (`@earendil-works/pi-coding-agent`) | 1.7.0 | |
| gentle-pi | 5.0.0 | assets embebidos; ODD y RDD activos |
| gentle-ai | 5.1.0 | `C:\Users\alber\go\bin\gentle-ai.exe` |
| Engram | presente y alcanzable | MCP por stdio responde al handshake |
| Go | go1.26.1 windows/amd64 | coincide con el stack del arranque |
| gh | 2.97.0 | autenticado como `aam9063`, scopes `gist`, `read:org`, `repo` |
| git | 2.49.0.windows.1 | `core.autocrlf` activo; ver `.gitattributes` |
| Node / npm | v24.22.1 / 11.19.1 | |
| staticcheck | 2026.2.2 (0.8.2) | |
| govulncheck | presente | |
| make | **ausente** | ver AO-2 |

RDD: `on` por decisión global, sin anulación local del clon. La profundidad la decide el riesgo del
cambio congelado y no se toca en cada tarea.

### Avisos del entorno

`gentle-ai doctor` termina en `degraded` con cuatro avisos. Ninguno bloquea el trabajo; se anotan
para que no se confundan con fallos del proyecto:

1. `tool:gentle-ai`: dos copias en `PATH` (`C:\Users\alber\go\bin` y
   `C:\Users\alber\AppData\Local\gentle-ai\bin`). Se está ejecutando la de `go\bin`, versión 5.1.0.
2. `tool:engram`: dos copias en `PATH` (`AppData\Local\engram\bin` y `go\bin`).
3. `tool:claude`: dos copias en `PATH` (no afecta a este proyecto).
4. `pi:mcp`: el MCP integrado de Pi está desactivado en `settings.json` y no hay
   `pi-mcp-adapter`, así que los servidores de `mcp.json` no cargan. No afecta a iberdrola-cli: el
   MCP que este proyecto construye se prueba con la sonda stdio y con el inspector, no desde Pi.

## Puntos abiertos

- **AO-1. Línea base de CI en Windows.** La matriz de CI compila en Linux, macOS y Windows, pero el
  bucle local en Windows no puede ejecutar `make check` tal cual (AO-2). Antes de OPS-01 hay que
  decidir si el job de Windows del CI usa `make` (instalado en el runner) y el bucle local llama a
  `bash scripts/check.sh` directamente.
- **AO-2. `make` no está instalado en esta máquina.** Ni `make`, ni `gmake`, ni `mingw32-make`.
  Instalarlo es una acción de entorno del propietario. Mientras no esté, la verificación local se
  hace invocando `bash scripts/check.sh` directamente, y el `Makefile` es la interfaz para CI y para
  quien lo tenga instalado.
- **AO-3. Normalización de finales de línea.** `.gitattributes` fija `* text=auto eol=lf`; el commit
  inicial ya entró con `core.autocrlf` activo. Cualquier fichero que aparezca con CRLF en un diff se
  renormaliza en el PR que lo toque, nunca en un commit dedicado a ruido.
- **AO-4. Firmas de la puerta legal.** H-03 se entrega redactada y sin firmar. No se escribe código
  de acceso a una fuente hasta que `docs/legal.md` diga `go` para esa fuente, con la firma del
  propietario y la fecha.
