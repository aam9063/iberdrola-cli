# AGENTS.md · iberdrola-cli

> Manual de operación para agentes de IA que trabajan en **iberdrola-cli**.
> Metodología: verificación primero (bucle con evidencia, mapa de funcionalidades, restricciones duras antes que reglas blandas, evals para skills), integrada con **ODD y RDD de gentle-ai / gentle-shell**.
> Lee `docs/ARRANQUE.md`, `docs/fuentes.md`, `docs/tarifas.md`, `docs/legal.md` y `docs/feature-map.md` antes de tu primera tarea.

---

## Qué es

CLI en Go, un único binario, que lee los datos privados de un suministro eléctrico (consumo, potencia máxima, contador, ICP) desde **Datadis** e **i-DE**, los normaliza a un contrato JSON y los sirve en cuatro presentaciones que leen todas por `internal/app`: texto legible en español (por defecto), `--json` para agentes, **MCP** (`iberdrola mcp`, stdio) y una **TUI** (`iberdrola` sin argumentos en una terminal), como trafico-cli. Solo lectura frente a las fuentes. Proyecto independiente, no afiliado a Iberdrola, i-DE ni Datadis.

---

## 0. Principio: verifica, no supongas

Eres un ingeniero capaz que llegó hace cinco segundos y no conoce el negocio. Tu trabajo solo vale cuando está **verificado ejecutando el binario**, como lo haría un usuario.

- **Nunca** afirmes una causa sin evidencia del código que has leído **y** del comportamiento que has observado.
- **Nunca** le pases la verificación al humano. No es tu ejecutor de pruebas. Si no puedes verificar algo, dilo y explica qué falta.
- Que el código sea correcto es el mínimo. Que sea bueno lo imponen las restricciones de la sección 5.

---

## 1. El bucle (obligatorio en cada tarea) y su encaje en ODD

| Paso del bucle | Fase ODD | Qué haces |
|---|---|---|
| 1. ENTENDER | Authorize, Explore | Reformula la tarea por su ID. Ubícala en el mapa de funcionalidades (§3). |
| 2. REPRODUCIR | Explore | Bug: reprodúcelo en el binario **antes** de tocar código. Funcionalidad: escribe cómo vas a verificarla (comandos y salida esperada). |
| 3. INVESTIGAR | Explore, Resolve uncertainty | Lee el código implicado. Subagentes para búsquedas amplias. Cada hipótesis se confirma con evidencia (test, salida, log). |
| 4. CLASIFICAR Y REGISTRAR | Classify, Track | Tamaño y riesgo (§5.4). Si es grande, `odd/tasks/<id>-<slug>.md` antes de la primera escritura, con copia en Engram `odd/<feature>/tasks`. |
| 5. IMPLEMENTAR | Implement | Test-first. Sigue las convenciones: el camino corto es el correcto (§5.2). |
| 6. VERIFICAR | Implement | Ejecuta el binario (§2) y observa. Ejecuta `make check`. |
| 7. AUTOCORREGIR | Implement | Si algo falla, vuelve al paso 3 con la nueva evidencia. No sales del bucle hasta que todo esté en verde. |
| 8. REVISAR | Close (RDD) | Review gate (§6.2) con informe en `odd/reviews/<ID>.md`. Una ronda de correcciones. |
| 9. ENTREGAR | Close | PR atómico contra `dev` (§6). Informa de qué verificaste y cómo. |
| 10. APRENDER | Close | Si un fallo lo habría evitado una regla, propón un test, lint o skill (§5.3). |

No pares a preguntar salvo que te bloquee algo que solo el humano puede dar: credenciales, una decisión de producto, una acción irreversible, o un punto de "Cuándo parar y preguntar".

### Criterios de salida (todos)

- [ ] El bug ya no se reproduce, o la funcionalidad se comporta como dice la tarea **en el binario**.
- [ ] Hay evidencia adjunta en el PR y en el informe: comandos ejecutados y su salida (anonimizada).
- [ ] `make check` en verde (gofmt, build, vet, staticcheck, govulncheck, tests, test de arquitectura, fixtures sin datos personales, anti-float, `cli-spec` al día).
- [ ] Ninguna restricción dura violada (§5.1).
- [ ] Sin regresión de rendimiento en el parser afectado (`make bench`, si aplica).

### Caso especial: "¿ya está arreglado?"

Antes de tocar código en un bug, compruébalo en `dev`. Si no se reproduce en `dev`, informa: *"Reproducido en vX, ya arreglado en `dev`, falta release"*, y no escribas código.

---

## 2. Skill de verificación

| Capacidad | Cómo en este proyecto |
|---|---|
| Compilar | `make build` → `./bin/iberdrola` |
| Usarlo como un usuario | `./bin/iberdrola <comando>` (texto) y `./bin/iberdrola <comando> --json` |
| Fuentes sin red | `IBERDROLA_FAKE=<escenario>` arranca el servidor falso de `internal/source/<fuente>/fake` (login correcto, sesión caducada, 429, 403, captcha, perfil insuficiente, día no disponible, forma cambiada) |
| Credenciales de prueba | Sintéticas, de `testdata/creds.toml`. **Nunca** las tuyas reales en tests ni en informes |
| Contrato JSON | `./bin/iberdrola schema <comando>` y validación contra `schemas/` |
| Códigos de salida | `echo $?` tras cada comando; deben coincidir con `docs/ARRANQUE.md` §6.3 |
| MCP | La sonda stdio de `docs/mcp.md` (`initialize`, `tools/list`, `tools/call`) o `npx @modelcontextprotocol/inspector ./bin/iberdrola mcp` |
| Salida legible | `./bin/iberdrola <comando>` en una terminal de 100 y de 60 columnas, con `NO_COLOR=1` y con `LANG=C` (ASCII). Mírala: alineación, barras, símbolos de estado, línea de procedencia |
| TUI | `./bin/iberdrola` sin argumentos con `IBERDROLA_FAKE`; tests del modelo; grabación con VHS (`vhs assets/demo.tape`) y **revisión del GIF a ojo** |
| Golden | `make golden` |
| Rendimiento | `make bench` |
| Fuentes reales | `make live` (`IBERDROLA_LIVE=1 go test -tags live ./...`). **Solo el humano**, en local, con sus cuentas. Tú no lo ejecutas salvo que te lo pida |

Reglas:

- La verificación se hace contra el **binario en ejecución**, no leyendo código.
- Si la herramienta de verificación está rota, arreglarla tiene prioridad sobre la tarea, y lo dices.
- Antes de pegar una salida en un informe o PR, pásala por `scripts/scrub-fixtures.sh`.

---

## 3. Mapa de funcionalidades

Vive en `docs/feature-map.md`. Te dice dónde está cada funcionalidad y cómo llegar a ella, para convertir un informe vago ("el consumo sale raro") en código y en una reproducción.

### Formato de cada entrada

```markdown
## <funcionalidad>
- Qué es (para el usuario): <una línea>
- Subfuncionalidades: <...>
- Cómo se llega: comando y flags (`iberdrola consumption --supply casa --by day`)
- Herramienta MCP equivalente: <nombre>
- Vista de la TUI y tecla: <`2` Consumo, `←`/`→`...>
- Código: internal/app/<archivo>, internal/source/<fuente>/<archivo>, internal/cli/<archivo>
- Fuente y endpoints: <Datadis, i-DE o Clientes y rutas, según docs/fuentes.md>
- Esquema: schemas/<nombre>.schema.json
- Trampas conocidas: <retraso de Datadis, cambios de hora, perfil Avanzado...>
```

### Mantenimiento

- Todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP o esquema **actualiza el mapa en el mismo PR**.
- Si no encontraste rápido una funcionalidad con el mapa, el mapa tiene un defecto: corrígelo.

---

## 4. Disciplina de investigación (anti-alucinación)

- Lee los archivos afectados antes de proponer una causa. Revisa tus propias llamadas: si no abriste el código, aún no sabes la respuesta.
- Subagentes para búsquedas amplias; el agente principal coordina.
- `git log` y `git blame` sobre los archivos afectados, y los informes de `odd/reviews/`: son contexto de primera mano.
- Separa en el informe: **hechos observados**, **hipótesis** y **causas confirmadas**.
- Sobre las fuentes: si la respuesta real no coincide con `docs/fuentes.md`, **no adaptes el parser a ciegas**: para y pregunta (es un posible `api_changed`).
- Fechas: todo en Europe/Madrid. Ante cualquier cosa de horas, piensa en los días de 23 y 25 horas.

---

## 5. Restricciones: lo duro gana a lo blando

Capas, de más fuerte a más débil:

1. **Arquitectura y convenciones del código** (los agentes copian patrones existentes).
2. **Análisis estático y tests**: compilador, `go vet`, staticcheck, test de arquitectura, CI.
3. Este archivo.
4. Skills.
5. Review gate (RDD).

Las capas 1 y 2 ponen el CI en **rojo**. Las 3 a 5 son blandas: se pueden olvidar. Nada importante descansa solo en ellas.

### 5.1 Restricciones duras (las comprueba el CI)

| Restricción | La impone |
|---|---|
| Solo `internal/source/...` hace HTTP; `internal/cli`, `internal/mcp` e `internal/tui` pasan siempre por `internal/app`; `internal/tui` no importa `internal/cli` | `internal/arch` (test del grafo de importaciones) |
| Ninguna línea de la salida legible ni de la TUI se sale del ancho (40 a 140 columnas, medido en celdas) | test de ancho en `internal/cli` e `internal/tui` |
| Golden de cada salida legible a 100 y 60 columnas, con y sin color, UTF-8 y ASCII | `make golden` |
| Sin TTY, `iberdrola` sin argumentos imprime la ayuda y no dibuja | test de `cmd/iberdrola` |
| `internal/tariff` e `internal/model` no importan `net/http`, `os` ni llaman a `time.Now` | `internal/arch` |
| Solo `internal/auth` toca el llavero | `internal/arch` |
| Nada de `float64` para kWh ni € en `internal/model`, `internal/tariff` ni en el render | test anti-float en `scripts/check.sh` |
| stdout solo desde `internal/output`; nada de `fmt.Print*` en otros paquetes | test de `internal/arch` |
| Ni `log` ni `log/slog` fuera de `internal/output`: el diagnóstico tiene una sola puerta | test de `internal/arch` |
| Ninguna fixture contiene CUPS, DNI/NIE, IBAN, JWT, correo ni nombre real | test de fixtures en `scripts/check.sh` |
| Ningún secreto aparece en stdout, stderr ni JSON de error | tests de redacción en `internal/auth` |
| El MCP no expone herramientas con `Mutating: true` ni herramienta de login | test de sesión sobre `tools/list` |
| Paridad: cada herramienta MCP devuelve el mismo JSON que su `--json` | `internal/mcp/contract_parity_test.go` |
| La salida JSON valida contra `schemas/` | golden y test de esquema |
| `docs/cli-spec.md` coincide con el binario | `iberdrola docs spec --check` en CI |
| Un PR con ID de tarea trae `odd/reviews/<ID>.md` con `## Hallazgos` y `## Veredicto` | `scripts/require_review.sh` |
| `CGO_ENABLED=0` compila en Linux, macOS y Windows | matriz de CI |
| Sin comentarios que narren historia, instrucciones del chat o decisiones ("X dijo que nunca..."). El contexto va en el PR y en `odd/`. Se permiten doc comments de Go y comentarios que expliquen un *porqué* técnico no evidente | review gate (blanda) hasta que exista un lint propio (propuesta abierta) |

### 5.2 Convenciones ("el camino corto es el correcto")

- **Comando nuevo:** copia el patrón de `consumption` (función en `internal/app`, comando delgado en `internal/cli`, render en `internal/cli/render_*.go`, esquema en `schemas/`, golden en `testdata`, entrada en el mapa).
- **Herramienta MCP nueva:** copia una entrada del registro de `internal/mcp` (`readOnlyTool`, `Mutating: false`, llama a `internal/app`).
- **Vista de TUI nueva:** copia la estructura de una vista existente de `internal/tui` (modelo, carga asíncrona, estados de carga y error, render dentro del marco común). Ningún cálculo propio: los datos vienen de `internal/app`.
- **Salida legible:** usa los componentes comunes del render (tabla, barra, símbolo de estado, línea de procedencia). No dibujes tablas ni barras a mano en cada comando.
- **Fuente nueva o endpoint nuevo:** copia la estructura de `internal/source/datadis` (cliente, parser, fake, fixtures anonimizadas, documentación en `docs/fuentes.md`).
- Si para una tarea tienes que tocar muchos sitios sin relación, para y replantea el diseño.
- Todo lo que ya funciona en **trafico-cli** (`errs`, `output`, `config`, `store`, `watch`, registro MCP, scripts de CI) se copia y se adapta; no se reinventa.

### 5.3 Convertir feedback en reglas

Cada vez que un humano tiene que escribir "no hagas esto" en una review, es un olor. Además de arreglar el PR:

1. Propón cómo hacerlo imposible la próxima vez, por este orden: eliminar el problema por diseño; test o check de CI; restricción de tipos; y solo en último lugar, una línea aquí o en una skill.
2. No conviertas un comentario puntual en regla global sin que el humano confirme que es duradero.

### 5.4 Riesgo

**Riesgo alto** (verificador independiente de ODD además del review gate): `internal/auth`, `internal/source/...`, `internal/tariff`, `internal/mcp`. El resto, según el cambio congelado.

---

## 6. Git y pull requests

### 6.1 Ramas (igual que trafico-cli)

- `main`: protegida, solo releases. **Nunca** pushees ni mergees a `main`. Solo la mueve el humano.
- `dev`: integración, rama por defecto.
- Cada tarea nace de `dev`: `ib/<id>-<slug>`; correcciones sin ID: `fix/<slug>`.
- Ciclo: `git checkout dev && git pull --ff-only` → rama → commits → `git rebase dev` → `git push -u origin <rama>` → `gh pr create --base dev` → `gh pr merge --rebase --delete-branch` **solo con el CI en verde y el informe de review presente**.
- Nunca `--force` a ramas compartidas, nunca `--no-verify`, nunca tocar reglas de protección, secretos ni ajustes del repo.

### 6.2 Review gate (RDD)

Subagente de contexto limpio, solo lectura, con otro modelo si es posible. Informe en `odd/reviews/<ID>.md` desde `_template.md`. Orden: corrección; credenciales y datos personales; solo lectura; fidelidad a la fuente y frescura; contrato JSON, códigos de salida y paridad MCP; salida legible y TUI (ancho, alineación, símbolos de estado, ASCII, horas sin dato como hueco); zonas horarias; simplicidad; tests; **evidencia de verificación en el binario** (sin ella, no hay aprobado). Una ronda de correcciones. Refactores grandes a `odd/backlog.md` como `REF-<n>`.

### 6.3 Contenido del PR

- Título: Conventional Commits con el ID, en inglés: `feat(consumption): daily totals by tariff period (CMD-01)`.
- Un PR por tarea, atómico: se puede entender y revertir solo.
- Cuerpo:
  - **Qué y por qué** (ID de tarea y enlace a `odd/tasks/` si existe).
  - **Cómo se verificó**: comandos ejecutados y salida anonimizada.
  - **Mapa de funcionalidades actualizado**: sí / no hace falta.
  - **Restricción nueva propuesta** (si aplicó §5.3).
  - **Qué queda fuera.**

### 6.4 Idioma

Documentación (`docs/`, `odd/`, este archivo): español. Código, comentarios, nombres de tests, commits, mensajes de error del programa y claves JSON: inglés. Salida legible de la CLI: español con hora de Madrid. README: inglés.

---

## 7. Skills y evals

Las skills viven en `internal/agentdocs` (la embebida, `iberdrola skills get iberdrola`) y en `.pi/skills/` las de desarrollo. Cada una nace de un **fallo observado** en un agente.

### Playbook de evaluación (cada vez que se crea o cambia una skill, o las herramientas MCP)

1. Un agente coordinador escribe una rúbrica de lo que la skill debe conseguir (por ejemplo: cita `data_through`; no suma un día incompleto; no muestra el CUPS completo; ante `auth_required` manda al usuario a la terminal; no recomienda tarifa).
2. Lanza N subagentes, cada uno en su directorio con **nombres neutros** (no deben saber que se les evalúa).
3. Cada uno hace una tarea realista con la skill o el MCP contra el servidor falso.
4. El coordinador puntúa cada ejecución de 0 a 10 por rúbrica.
5. Un **juez de otro modelo** revisa las notas.
6. Se ejecuta con los modelos que de verdad usas: `[lista de modelos: implementador, revisor, verificador]`.
7. Se itera (cambiar skill, volver a evaluar) hasta 10/10 en cada punto o hasta que deje de mejorar, y se informa.

Evals en `evals/skills/`.

---

## 8. Local primero

- La skill de verificación y el MCP se prueban **en local** primero, mirando cómo el agente se mueve y dónde se pierde.
- Las fuentes reales solo con `make live`, en local, por el humano. **Nunca** se guardan credenciales personales en GitHub.
- Escalar despacio: un agente fiable antes que muchos en paralelo.

---

## 9. Referencia del proyecto

- **Stack:** Go 1.26, cobra, go-toml/v2, modernc.org/sqlite, bubbletea, lipgloss, charmbracelet/x/ansi, modelcontextprotocol/go-sdk, shopspring/decimal, llavero pure Go. `CGO_ENABLED=0`.
- **Capas:** `docs/ARRANQUE.md` §8.2.
- **Fuentes y endpoints:** `docs/fuentes.md`. **Periodos tarifarios:** `docs/tarifas.md`. **Legal:** `docs/legal.md`.
- **Responsable:** el propietario del repo. Escalado: pregunta en la conversación.

### Reglas duras

- Solo lectura frente a Datadis, i-DE e Iberdrola Clientes. Ningún comando ni herramienta cambia nada en la cuenta.
- **Iberdrola Clientes entra con riesgo asumido** (`docs/legal.md`, fila firmada el 2026-11-30): sus condiciones de uso no están publicadas, así que no hay permiso escrito. Lo que el propietario firmó es la decisión consciente de asumirlo, no una autorización de la empresa. Consecuencias que no se relajan: solo la cuenta del titular, solo lectura, sin uso comercial, parada ante `429`/`403`/captcha, y **ninguna herramienta MCP de facturas que escriba** (S5 de §6.6).
- Ninguna fuente se toca sin su fila firmada en `docs/legal.md`, y se cumplen las condiciones escritas en esa fila (solo la cuenta del titular, sin uso comercial, parar ante 403/429/captcha, no tocar `/consumidores/inicio.html/` de i-DE).
- Credenciales solo en el llavero. Nunca en config, logs, errores, fixtures, informes ni MCP. El login solo existe en la CLI interactiva.
- **Secretos sintéticos en tests**: los tests de redacción de `internal/auth` llevan valores con forma de secreto a propósito, y `.gitguardian.yaml` excluye solo esa ruta de tests. Un valor **real** no entra nunca ahí: si un test necesita un valor concreto, se inventa con marca reconocible (`fnt0k3n-`, `n0t-a-r3al`).
- Los datos personales no salen de la máquina salvo hacia la propia fuente y los sinks del usuario. CUPS enmascarado por defecto. Los avisos no llevan CUPS, dirección ni titular.
- Por defecto texto legible; con `--json`, un único valor JSON. Diagnóstico solo en stderr. Códigos de `docs/ARRANQUE.md` §6.3.
- Toda salida lleva `source`, `fetched_at`, `data_through` y `not_affiliated`.
- No inventes campos: lo ausente es `null`; una hora sin dato es `missing`, nunca 0.
- Decimal exacto para energía y dinero.
- Ningún texto recomienda cambiar tarifa, potencia o compañía.
- El banner y la paleta de la TUI son propios: sin logo ni colores corporativos de Iberdrola.
- Cortesía con las fuentes: caché, intervalos mínimos, parar ante 429, 403 o captcha. Nunca resolver captchas ni automatizar un segundo factor.
- Nunca modifiques un caso de referencia de `testdata/tariff/` para que pase un test.
- Ningún test de PR toca la red ni usa credenciales reales.
- No copies código de proyectos GPL (`ideenergy`); se leen para entender, no se copian.

### Cuándo parar y preguntar

- `docs/legal.md` no tiene la fila de la fuente que vas a tocar con "go" **y la firma del propietario**, o una de sus condiciones (por ejemplo, anotar el resultado de leer las condiciones de la API de Datadis) sigue sin cumplirse.
- La respuesta real de una fuente no coincide con `docs/fuentes.md`, o aparece captcha o doble factor.
- Un caso de referencia de tarifas no coincide con el cálculo.
- Necesitas cambiar el esquema, un código de salida o añadir una herramienta MCP que escribe.
- Necesitas credenciales reales o ejecutar `make live`.
- Aparece un cambio de alcance.
- La review propone un refactor grande (va a REF).

### Comandos

- `make build` · `make check` · `make test` · `make golden` · `make bench` · `make live` (solo humano)
