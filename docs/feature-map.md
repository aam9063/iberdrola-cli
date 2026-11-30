# Mapa de funcionalidades

> **Estado: primer árbol de comandos en marcha.** `internal/cli` tiene las primitivas de render de
> CORE-01 y, desde AUTH-01 parte 2, el árbol cobra de `auth` (login, status, logout con sus goldens);
> los comandos de datos (`supply`, `consumption`, …) no existen todavía — la tabla de abajo los
> espera. Este documento nace en OPS-02 con el formato que pide `AGENTS.md` §3 y una tabla de
> dónde aterrizará cada funcionalidad según el backlog de `docs/ARRANQUE.md`. La regla es dura desde
> ya: **todo PR que añada, mueva, renombre o quite un comando, flag, herramienta MCP o esquema
> actualiza este mapa en el mismo PR**.

## Formato de cada entrada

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

## Funcionalidades

## auth — credenciales del llavero (AUTH-01)

- Qué es (para el usuario): guardar, consultar y borrar las credenciales de las tres fuentes en el
  llavero del sistema, sin mostrar nunca el valor (ni siquiera un prefijo).
- Subfuncionalidades: `auth login --source <fuente>` (usuario + contraseña para datadis/ide, o token
  de sesión para clientes; leído con eco oculto en una terminal, nunca por flag ni por tubería),
  `auth status` (por fuente: existe, tipo, cuándo se guardó y si parece caducada),
  `auth logout [--source <fuente>|--all] [--yes]` (borrado local con confirmación; sin terminal
  exige `--yes`).
- Cómo se llega: `iberdrola auth login --source datadis` · `iberdrola auth status` ·
  `iberdrola auth status --source ide` · `iberdrola auth logout --source datadis` ·
  `iberdrola auth logout --all`. Flag global `--no-color`.
- Herramienta MCP equivalente: **ninguna** (S4 de `docs/ARRANQUE.md` §6.6: no hay herramienta de
  login; P-06: las credenciales nunca pasan por el protocolo MCP).
- Vista de la TUI y tecla: **ninguna** (T-S8: la TUI nunca pide ni muestra contraseñas; ante
  `auth_required` remite a ejecutar `iberdrola auth login` en la terminal).
- Código: `internal/cli/root.go` (árbol cobra y plantillas de ayuda), `internal/cli/auth.go`
  (login/status/logout y la traducción de errores a español), `internal/cli/prompts.go` (prompter
  con `golang.org/x/term`), `internal/cli/render_auth.go` (tablas y tarjetas) y `internal/auth`
  (llavero y redacción, reviewado en AUTH-01 parte 1); enganche en `cmd/iberdrola/main.go`.
- Fuente y endpoints: **ninguna**: todo es local frente al llavero del sistema (servicio
  `iberdrola-cli`, una entrada por fuente; ADR 0004).
- Esquema: no hay esquema todavía: la salida legible tiene goldens en `testdata/render/`
  (`auth-status-*`, 100 y 60 columnas, UTF-8/ASCII, con y sin color). `--json` no se ofrece en
  `auth`: el contrato JSON de datos llega con los esquemas embebidos de MODEL-01/CMD-01.
- Trampas conocidas: sin llavero (p. ej. Linux sin Secret Service) toda operación da
  `auth_required` (exit 3); la contraseña no se acepta por flag ni por tubería (`usage`, exit 2);
  `auth logout` sin terminal exige `--yes` (`confirmation_required`, exit 2) y `s/N` dentro de una;
  `--all` borra las tres entradas a la vez (es la credencial local completa, y lo dice el prompt);
  clientes se guarda como credencial de tipo sesión sin caducidad conocida («caducada: no» significa
  solo que el llavero no registra fin; la fuente la rechazará si expiró); una credencial corrupta en
  el llavero es `internal` (exit 1) y se arregla con `auth login`; el borrado continúa aunque el
  blob esté corrupto (el estado final pedido es no tener credencial).

## Dónde aterrizará cada una

Sirve para convertir un informe vago («el consumo sale raro») en el paquete correcto antes de que
exista el comando. Los nombres de comando y flags salen de `docs/ARRANQUE.md` §5.1; la tarea que los
estrena, de §14. Cuando ambos discrepen, manda §14 y se corrige esta tabla en el mismo PR.

| Funcionalidad | Comando previsto | Tarea | Paquete probable |
|---|---|---|---|
| Suministros y alias | `supply list`, `supply alias` | CMD-01 | `internal/app`, `internal/cli` |
| Consumo horario, diario y mensual | `consumption --by hour\|day\|month` | CMD-01 | `internal/app`, `internal/cli`, `internal/source/datadis` |
| Reparto punta/llano/valle | `consumption periods` | CMD-01, TAR-01 | `internal/tariff`, `internal/app` |
| Comparación entre periodos | `consumption compare` | CMD-01 | `internal/app` |
| Potencia máxima frente a la contratada | `power max` | CMD-01 | `internal/app`, `internal/source/datadis` |
| Lectura instantánea del contador | `meter now` | CMD-02 | `internal/source/ide` |
| Estado del ICP | `icp status` | CMD-02 | `internal/source/ide` |
| Facturas | `bill list\|show\|download` | CMD-03 | `internal/source/clientes` |
| Vigilancias y avisos | `watch add\|list\|remove\|check\|run` | WATCH-01 | `internal/watch`, `internal/store` |
| Vigilancias como servicio | `watch service install\|uninstall\|status` | WATCH-02 | `internal/watch` |
| Salud de las fuentes | `sources status` | CMD-01 | `internal/app` |
| Servidor MCP | `iberdrola mcp` | MCP-01..03 | `internal/mcp` |
| Instalación y actualización | `update`, `install.sh` | REL-01 | `internal/cli`, `.goreleaser.yaml` |
| TUI | `iberdrola` sin argumentos en una terminal | TUI-01..06 | `internal/tui` |
| Contrato, ayuda y diagnóstico | `schema`, `skills get`, `docs spec`, `doctor` | AGENT-01 | `internal/agentdocs`, `internal/output` |

## Mantenimiento

- Cada tarea que estrene un comando **sustituye su fila** de la tabla de arriba por una entrada
  completa con el formato de §3, o añade la entrada y borra la fila.
- Si no encontraste rápido una funcionalidad con este mapa, el mapa tiene un defecto: corrígelo en el
  mismo PR en que te diste cuenta.

## Esquemas publicados

Viven en `schemas/` y se embeben en el binario para servirlos con `iberdrola schema <comando>`
(AGENT-01). Los valida el test de `internal/model` contra los goldens de `testdata/model/`, así que un
tipo que emita algo fuera de contrato rompe el build, no la confianza.

| Esquema | Qué describe | Golden | Notas |
|---|---|---|---|
| `supply.schema.json` | Un suministro (§4.1) | `testdata/model/supply.golden.json` | `cups` ausente por defecto; la dirección y el titular no están en el modelo |
| `consumption.schema.json` | Serie de consumo y totales (§4.2) | `testdata/model/consumption.golden.json` | El esquema **obliga** a que `missing` lleve `kwh: null`: un cero disfrazado de dato ausente no valida |
| `max-power.schema.json` | Potencias máximas por mes y periodo (§4.3) | `testdata/model/max-power.golden.json` | `contracted_kw` nulo obliga a `ratio` nulo: la comparación no se inventa |

Cambiar un esquema es un PR propio (P-11) y sube `schema_version`, que es una constante en los tres.
