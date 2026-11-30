# Mapa de funcionalidades

> **Estado: esqueleto.** Ningún comando existe todavía (`internal/cli` tiene primitivas de render,
> no comandos). Este documento nace en OPS-02 con el formato que pide `AGENTS.md` §3 y una tabla de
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

_Ninguna todavía._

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
