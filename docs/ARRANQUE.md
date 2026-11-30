# iberdrola-cli: documento de arranque

Versión 0.1 · 28 de noviembre de 2026 · Estado: diseño. Ningún código de este documento se ha ejecutado todavía.

> Este documento es la fuente de verdad para crear el repositorio. Lo leen tus agentes en gentle-shell (Pi) con ODD y RDD. Si algo de aquí contradice a `AGENTS.md`, manda `AGENTS.md` y se corrige este documento en un PR. La plantilla de proyecto es **trafico-cli** (`github.com/aam9063/trafico-cli`, commit `4e5d19d`): todo lo que allí ya funciona se copia y se adapta, no se reinventa.

**Aviso de estado.** trafico-cli lee datos abiertos con licencia CC BY. Este proyecto no: lee **tus datos privados** de tu cuenta, a través de APIs que Iberdrola no documenta para terceros (salvo Datadis, que es la plataforma del sector). Es el mismo carril que vodafone-cli o renfe-cli. Por eso la Ola 0 tiene una **puerta legal con decisión go/no-go** (H-03) y spikes de reconocimiento antes de escribir código de acceso. La sección 2 separa lo confirmado de lo que no.

**Estado de la puerta legal (2026-11-30).** `docs/legal.md` recoge el texto de las condiciones leído en origen y la decisión **firmada** por el propietario: **Datadis go condicionado, i-DE go condicionado, Iberdrola Clientes go con riesgo asumido**. Quedan dos condiciones sin cumplir, ambas dentro de las cuentas del propietario: las condiciones de la API de Datadis (bloquea SPIKE-01) y lo aceptado al registrarse en i-DE (bloquea SPIKE-02). Iberdrola Clientes no tiene condiciones publicadas: el propietario asumió el riesgo el 2026-11-30, y eso es una decisión con fecha, no un permiso. **La v1 cubre las tres fuentes: consumo, potencia, contador, ICP y facturas.**

---

## 0. Cómo usar este documento

1. Haz la Ola 0 (sección 14): harness, repo con `main` y `dev`, puerta legal (H-03), cuentas (H-04) y los spikes. Los cuatro spikes están activos: SPIKE-03 (Iberdrola Clientes) entra con riesgo asumido, no con permiso escrito. H-04 y los spikes los ejecuta un **titular voluntario**: el propietario no tiene suministro con estas empresas (ADR 0002, `docs/legal.md` §8).
2. Si H-03 sale **no-go** para una fuente, esa fuente queda fuera. Si sale no-go para todas, el proyecto se detiene. Solo se toca una fuente cuya fila de `docs/legal.md` lleve tu firma.
3. Crea el repo `aam9063/iberdrola-cli` con `main` como rama por defecto (decisión del 2026-11-30; ver `docs/adr/0001-workflow.md`, que sustituye a la versión anterior de este punto). Copia este archivo como `docs/ARRANQUE.md` y el `AGENTS.md` que lo acompaña a la raíz, con `README.md` en inglés y `LICENSE` MIT. **No** se crea `CLAUDE.md`: el harness es Pi.
4. Abre gentle-shell en la carpeta del repo y pega el prompt de la sección 16.
5. Autoriza ola por ola. Los agentes commitean, pushean, abren el PR contra `dev` y lo mergean con el CI en verde. **`main` solo la mueves tú.**

---

## 1. Qué es y para qué sirve

**iberdrola-cli** es una herramienta de línea de comandos open source (MIT), un único binario en Go, que lee los datos de tu suministro eléctrico (consumo horario, potencia máxima demandada, lectura del contador, estado del ICP) y los sirve:

- **al humano**, en texto legible en español por defecto;
- **al agente**, con `--json` (un único valor JSON con contrato estable) y con un **servidor MCP** (`iberdrola mcp`) para hablarle en lenguaje natural desde Claude, Cursor, Codex o Pi;
- **al humano que abre el binario a mano**, con una **TUI** como la de trafico-cli: `iberdrola` sin argumentos en una terminal abre una ventana con banner, menú y vistas navegables.

Son cuatro presentaciones (texto, JSON, MCP y TUI) de los mismos datos, y las cuatro leen por `internal/app`.

Ejemplos de uso real con un agente:

- "¿Cuánto consumí la semana pasada y en qué horas?"
- "¿Qué parte de mi consumo cae en punta, llano y valle?"
- "¿Cuál fue mi potencia máxima demandada este año? ¿Me sobra potencia contratada?" (cifras, no consejo)
- "¿Está saltado el ICP de casa?"
- "Avísame si un día consumo más de 15 kWh, o si salta el ICP."

### 1.1 Lo que NO hace (no objetivos)

- **No escribe nada en tu cuenta en la v1.** No cambia potencia, tarifa ni contrato, no rearma el ICP, no envía lecturas, no paga. Igual que el MCP de trafico-cli: el registro de herramientas sabe distinguir las de escritura y un test impide exponerlas (sección 6.6).
- **No es asesoramiento.** Muestra cifras y comparaciones; no dice "te conviene" cambiar de tarifa o de potencia.
- **No es oficial** ni está afiliado a Iberdrola, i-DE ni Datadis (sección 2.6).
- **No saca tus datos de tu máquina** salvo hacia la propia fuente y hacia los destinos de aviso que tú configures (P-07).
- **No lleva un LLM dentro.** Determinista; el agente razona.
- **Facturas con riesgo asumido.** Iberdrola Clientes entra en la v1 por decisión del propietario del 2026-11-30: sus condiciones de uso no están publicadas, así que no hay permiso escrito y la fila de `docs/legal.md` lo dice. Solo lectura y sin reclamaciones: esta CLI no envía nada a la comercializadora.
- **No calcula el importe de una factura futura en la v1.** Eso exige precios de mercado y peajes; queda como decisión abierta (D-06).

### 1.2 Por qué es distinta de lo que ya existe

Búsqueda hecha el 28-11-2026 (no exhaustiva):

| Proyecto | Qué es | Límites que veo |
|---|---|---|
| `hectorespert/python-oligo` (MIT) | Cliente Python no oficial de i-DE: lectura instantánea, estado ICP, consumo y generación por periodo | Librería Python; sin contrato JSON, sin MCP |
| `ldotlopez/ideenergy` (GPL-3.0) y `ha-ideenergy` | Cliente de i-DE e integración de Home Assistant; exige perfil avanzado | Pensado para Home Assistant; GPL |
| `pyberdrola` (0.0.12) | CLI Python que lista facturas de Iberdrola Clientes con la API de la app de iOS | Muy pequeña y antigua; solo facturas |
| `datadis`, `ctr-datadis` (Python) y `e-data` (Home Assistant) | Clientes de la API de Datadis | Librerías; sin CLI para agentes ni MCP |

No he visto **ninguna CLI en Go ni ningún servidor MCP** que junte distribuidora (contador, consumo, potencia) y Datadis bajo un contrato JSON estable para agentes. Ese es el hueco. Antes de publicar, repite la búsqueda (QA-01).

---

## 2. Las fuentes de datos

### 2.1 Tres fuentes en origen, dos en la v1

"Iberdrola" son en realidad dos empresas con dos áreas de cliente distintas, más una plataforma del sector. La v1 usa las dos primeras:

| Fuente | Quién es | Qué tiene | Cómo se entra |
|---|---|---|---|
| **Datadis** (`datadis.es`) | Plataforma creada por las distribuidoras españolas | Suministros (CUPS), consumo horario, potencias máximas, datos de contrato. Vale también si tu distribuidora no es i-DE | Usuario y contraseña de Datadis; API privada asociada a tu cuenta |
| **i-DE** (`www.i-de.es`) | Distribuidora del grupo Iberdrola | Contador: lectura instantánea, estado del ICP, consumo y generación por periodo, potencias máximas | Usuario de i-DE con **perfil avanzado** para descargar datos |
| **Iberdrola Clientes** (`iberdrola.es` y su app) | Comercializadora | Facturas, contrato, tarifa | **En la v1 con riesgo asumido** (condiciones de la app no públicas; API sin documentar; decisión firmada el 2026-11-30) |

Regla de producto: **los datos del contador vienen de la distribuidora, no de quien te vende la luz.** Por eso el consumo se pide primero a Datadis o a i-DE, y las facturas a Iberdrola Clientes.

### 2.2 Lo confirmado

- Datadis existe como canal común de las distribuidoras para que cada consumidor consulte sus datos, y permite autorizar a terceros. La propia web del grupo Iberdrola lo explica.
- Datadis tiene una API privada por cuenta en `https://datadis.es/api-private/api/` con, al menos, `get-supplies`, `get-consumption-data` y `get-max-power` (visto en clientes de terceros y en issues públicas). Los datos llegan con retraso: normalmente el último día completo aparece dos o más días después.
- El área de clientes de i-DE distingue perfil "Consulta" y perfil "Avanzado"; el avanzado es el que permite descargar datos.
- La API web de i-DE está en `https://www.i-de.es/consumidores/rest/`. Las librerías `python-oligo` e `ideenergy` usan, entre otros: `loginNew/login`, `loginNew/mantenerSesion`, `cto/listaCtos`, `detalleCto/detalle`, `cto/seleccion`, `escenarioNew/obtenerMedicionOnline/24` (lectura instantánea), `rearmeICP/consultarEstado`, `consumoNew/obtenerDatosConsumoPeriodo/...`, `consumoNew/obtenerDatosGeneracionPeriodo/...`, `consumoNew/obtenerPotenciasMaximasRangoV2`. **Esto prueba que existen, no que sean estables ni que su uso esté permitido.**
- La comercializadora y la distribuidora tienen áreas privadas distintas.
- La Ley 24/2013 del Sector Eléctrico (art. 44.1.m, verificado en el BOE el 2026-11-30) reconoce al consumidor el derecho a tener a su disposición sus datos de consumo. Es el derecho al dato, no a un canal técnico: el canal lo deciden las condiciones de cada plataforma (`docs/legal.md` §3.4).
- i-DE publica manuales oficiales que dicen que el perfil Avanzado permite descargar datos y que existe descarga masiva multicontrato. No es una autorización de acceso automatizado.

### 2.3 Lo NO confirmado (lo resuelven H-03 y los spikes)

| Pregunta | Dónde se resuelve |
|---|---|
| ¿Permiten las condiciones de uso de Datadis y de i-DE el acceso automatizado de un usuario a sus propios datos? Los textos públicos no lo prohíben ni lo autorizan; faltan las condiciones de la API de Datadis (tras el login) y lo que aceptaste al registrarte en i-DE | H-03, con tus dos comprobaciones |
| Documentación oficial de la API de Datadis, límites, caducidad del token, si hace falta marcar "API pública" | SPIKE-01 |
| Forma real de las respuestas de i-DE, sesión, captcha o doble factor, límites | SPIKE-02 |
| ¿Hay API usable de Iberdrola Clientes? ¿Pide doble factor? ¿Las facturas se descargan como PDF? | SPIKE-03 |
| Periodos de la tarifa 2.0TD y festivos que cuentan como valle | SPIKE-04 |
| Si un uso recurrente provoca bloqueos de cuenta (hay usuarios de Home Assistant que lo temen) | SPIKE-01 y SPIKE-02, con medición |

### 2.4 Cortesía con las fuentes

- Caché agresiva: los días cerrados de consumo no cambian; se guardan y no se vuelven a pedir salvo `--refresh`.
- La lectura instantánea de i-DE **consulta el contador en ese momento** y es lenta. Límite duro: una cada 15 minutos por suministro, configurable hacia arriba, nunca hacia abajo.
- Vigilancias: una consulta al día por defecto; suelo de 1 hora.
- Ante `429`, `403`, captcha o bloqueo: parar, devolver `rate_limited` o `blocked`, no reintentar en bucle.
- `User-Agent` honesto (`iberdrola-cli/<versión> (+URL del repo)`), nunca un correo personal.

### 2.5 Datos personales

Todo lo que maneja esta CLI es dato personal: CUPS, dirección, titular, consumo (revela hábitos). Ver P-06 y P-07. Las respuestas de i-DE incluyen campos como el número de cuenta bancaria (visto en los mocks de `ideenergy`): el parser los descarta y nunca llegan al modelo.

### 2.6 Marca y atribución

- El README, `doctor`, la skill y el MCP dicen: **"Proyecto independiente, no afiliado ni respaldado por Iberdrola, i-DE ni Datadis."**
- Sin logos ni colores corporativos ni nada que sugiera oficialidad. El nombre `iberdrola-cli` sigue la convención de `vodafone-cli`; H-03 confirma que no hay problema de marca (si lo hay, se renombra antes de publicar).
- Cada respuesta lleva `source` (`datadis`, `ide` o `clientes`) y `fetched_at`.

---

## 3. Principios no negociables

| ID | Principio |
|---|---|
| P-01 | **stdout solo datos.** Texto legible en español por defecto; con `--json`, un único valor JSON. Diagnóstico solo en stderr. Igual que trafico-cli. |
| P-02 | **Solo lectura frente a las fuentes en la v1.** Ningún comando ni herramienta MCP cambia nada en tu cuenta. |
| P-03 | **Cortesía** (2.4). Nunca se eluden captchas, límites ni bloqueos. |
| P-04 | **Fidelidad a la fuente.** No se inventan campos: lo que la fuente no trae es `null`. Las horas sin dato son `missing`, nunca 0. Se conserva el valor original. |
| P-05 | **Procedencia visible.** Toda respuesta lleva `source`, `fetched_at`, `data_through` (último instante con dato completo) y `not_affiliated: true`. |
| P-06 | **Credenciales.** Solo en el llavero del sistema (o variable de entorno para CI local). Nunca en el archivo de config, en logs, en errores, en fixtures ni en el MCP. El login solo existe en la CLI interactiva. |
| P-07 | **Tus datos no salen de tu máquina** salvo hacia la propia fuente y hacia los sinks que tú configures. El CUPS sale enmascarado por defecto (`ES0021…AB1F`) y se usan alias (`casa`). Los avisos no llevan CUPS, dirección ni titular. |
| P-08 | **Frescura visible.** Si los datos de ayer aún no han llegado (retraso normal de Datadis), se dice con `meta.data_through` y una advertencia; no se presenta un día incompleto como completo. |
| P-09 | **Decimal exacto** para energía (kWh, 3 decimales) y dinero (€). Nada de `float64` en `internal/model`, `internal/tariff` ni en el render. |
| P-10 | **Sin asesoramiento.** Ningún texto dice "te conviene", "deberías bajar la potencia" ni similares. Cifras, comparaciones y lo que falta saber. |
| P-11 | **Contrato estable.** JSON con `schema_version`; cambios de esquema en PR aparte. El MCP devuelve exactamente el mismo JSON que `--json`. |
| P-12 | **Tests sin red ni credenciales.** Fixtures reales **anonimizadas** y un servidor falso. La red real solo en `make live`, en local y con tus credenciales. |
| P-13 | **Verificar, no suponer** (AGENTS.md §0). Una tarea no se cierra sin ejecutar el binario como lo haría un usuario y adjuntar la evidencia. |

---

## 4. Modelo de datos normalizado

### 4.1 Suministro

| Campo | Tipo | Notas |
|---|---|---|
| `alias` | cadena | Nombre local que pones tú (`casa`) |
| `cups_masked` | cadena | Siempre presente |
| `cups` | cadena o ausente | Solo con `--show-cups` |
| `distributor` | cadena | Nombre y código de distribuidora |
| `tariff` | cadena o `null` | `2.0TD`, `3.0TD`… |
| `contracted_power_kw` | lista de decimales | Por periodo (P1, P2) |
| `sources` | lista | Fuentes donde se ha visto este suministro |

La dirección y el titular **no** forman parte del modelo.

### 4.2 Consumo

Serie de puntos `{start, end, kwh, status}` con `status` ∈ `real`, `estimated`, `missing`, y en autoconsumo `exported_kwh`. Agregados por `hour`, `day`, `month`. Horas en Europe/Madrid, con los cambios de hora resueltos (días de 23 y 25 horas): **un test por cada cambio de hora**.

### 4.3 Potencia máxima

`{period, timestamp, kw}` por mes y periodo, más `contracted_kw` para comparar. La comparación es una cifra (`ratio`), no una recomendación.

### 4.4 Lectura del contador y ICP

`meter now`: `{read_at, instant_power_w, cumulative_kwh}`. `icp status`: `{state: on|off|unknown, checked_at}`.

### 4.5 Factura

`{id, issued_at, period_from, period_to, amount_eur, energy_kwh, status: paid|pending|unknown, has_pdf}`. Sin IBAN ni dirección. Entra en la v1 con riesgo asumido (D-11); el parser descarta IBAN, dirección y titular antes de que nada llegue al modelo.

### 4.6 Periodos de la tarifa 2.0TD

`internal/tariff` reparte el consumo en punta, llano y valle con las reglas de `docs/tarifas.md` (SPIKE-04): franjas horarias, fines de semana y festivos nacionales como valle. Es puro (sin red, sin reloj) y **de riesgo alto**: casos de referencia calculados a mano que ningún agente puede editar para que pase un test.

---

## 5. Diseño de la CLI

Binario `iberdrola` (D-02). Comandos y flags en inglés, salida en español, como en trafico-cli (ADR 0002 de trafico).

### 5.1 Comandos

| Comando | Fuente | Qué hace |
|---|---|---|
| `auth login --source datadis\|ide` | | Pide usuario y contraseña de forma interactiva y los guarda en el llavero |
| `auth status` · `auth logout` | | Estado de cada fuente sin mostrar secretos; borrado |
| `supply list` · `supply alias <cups> <alias>` | Datadis o i-DE | Suministros y alias locales |
| `consumption --supply casa --from --to --by hour\|day\|month` | Datadis, i-DE como alternativa | Consumo |
| `consumption periods --supply casa --month 2026-10` | | Reparto punta, llano y valle |
| `consumption compare --supply casa --month 2026-10 --vs 2025-10` | | Comparación de dos periodos |
| `power max --supply casa --year 2026` | Datadis o i-DE | Potencias máximas frente a la contratada |
| `meter now --supply casa` | i-DE | Lectura instantánea (cortesía 2.4) |
| `icp status --supply casa` | i-DE | Estado del ICP |
| `bill list` · `bill show <id>` · `bill download <id> --out <dir>` | Iberdrola Clientes | Facturas. `download` escribe solo en `--out` y no sobrescribe sin `--yes` |
| `watch add/list/remove/check/run` · `watch service install/uninstall/status` | | Vigilancias (v0.2) |
| `sources status` | | Salud de cada fuente: última respuesta, latencia, `data_through` |
| `mcp` | | Servidor MCP por stdio (sección 6.6) |
| (sin argumentos) | | TUI interactiva si hay terminal; si no, la ayuda (sección 5.4) |
| `schema <comando>` · `skills get iberdrola` · `docs spec` | | Contrato, skill embebida, referencia |
| `doctor` · `version` · `update` | | Diagnóstico y mantenimiento |

`--source` permite forzar una fuente; si no, se usa la preferencia de la config (D-03: Datadis primero).

### 5.2 Salida legible (pretty) bien formateada desde el principio

La salida legible no es un extra del final: se construye en **CORE-01**, antes que ningún comando, y cada comando nace con su render y su golden. Reglas, heredadas de trafico-cli y ampliadas:

- **Modo:** texto legible por defecto; `--json` para el contrato. La TUI es aparte (5.4).
- **Tablas con lipgloss**, columnas numéricas alineadas a la derecha y con el mismo número de decimales (kWh con 2 en pretty, 3 en JSON; € con 2).
- **Formato es-ES** (`1.234,56 kWh`, `98,40 €`) y **hora de Madrid** con el día de la semana (`lun 17 nov`).
- **Barras de texto** para que el consumo se lea de un vistazo: por hora en `consumption --by hour`, por periodo en `consumption periods`, y potencia máxima frente a la contratada en `power max`. Con bloques Unicode (`▁▂▃▄▅▆▇█`) y alternativa ASCII (`#`) si la terminal no es UTF-8.
- **El estado se dice con texto y símbolo, no solo con color:** `● real`, `◌ estimado`, `· sin dato`. Las horas sin dato se ven como hueco, nunca como barra a cero.
- **Ancho adaptable:** se mide el ancho de la terminal; por debajo de 60 columnas, diseño vertical en tarjetas. Ninguna línea se sale del ancho (test de 40 a 140 columnas, medido en celdas con `ansi.StringWidth`, como el marco de la TUI de trafico-cli).
- `NO_COLOR`, `--no-color` y `TERM=dumb` respetados.
- **Siempre** la línea final de procedencia: fuente, datos completos hasta, consultado el, y el aviso de no afiliación.
- **Paleta propia**, sin los colores corporativos de Iberdrola (2.6).
- Golden de cada render a 100 y 60 columnas, con y sin color, UTF-8 y ASCII (`make golden`).

Ejemplo de `consumption --by day` (datos inventados):

```
Consumo · casa (ES0021…AB1F) · semana 17-23 nov 2026                    Datadis

 Día         Total     Punta   Llano   Valle
 lun 17   11,42 kWh    3,10    4,02    4,30   ▆▆▆▆▆▆▆▆▆▆▆
 mar 18   10,87 kWh    2,95    3,80    4,12   ▆▆▆▆▆▆▆▆▆▆
 mié 19   12,05 kWh    3,40    4,15    4,50   ▆▆▆▆▆▆▆▆▆▆▆▆
 …
 dom 23    9,64 kWh    0,00    0,00    9,64   ▆▆▆▆▆▆▆▆▆
 ──────────────────────────────────────────
 Total    74,18 kWh   17,30   24,51   32,37
 Reparto               23 %    33 %    44 %

Datos completos hasta el dom 23 nov a las 23:59 (Madrid) · consultado el 28 nov, 17:40
Fuente: Datadis · Proyecto independiente, no afiliado a Iberdrola, i-DE ni Datadis
```

Ejemplo de `consumption --by hour --date 2026-11-19` (inventado):

```
Consumo por hora · casa · mié 19 nov 2026                               Datadis

 00  0,21 ▂        valle      12  0,38 ▃        punta
 01  0,18 ▂        valle      13  0,95 ▇        punta
 …                            …
 08  0,62 ▅        llano      20  1,10 █        punta
 09  0,44 ▃        punta      21  0,87 ▆        punta

 Pico: 20:00-21:00 con 1,10 kWh · Total 12,05 kWh · Horas sin dato: ninguna
```

### 5.3 Vigilancias (v0.2)

Eventos: `consumption.daily_over` (un día supera un umbral), `icp.off` (ICP saltado, con su propio intervalo mínimo), `source.stale` (la fuente lleva más de N días sin datos nuevos). Sinks: `stdout`, `ntfy`, `webhook`, `exec`, como en trafico-cli. Ventanas horarias con la misma sintaxis (`"lun-vie 07:00-09:00"`). El aviso lleva el alias y la cifra, nunca el CUPS, la dirección ni el titular.

### 5.4 TUI (como la de trafico-cli)

Misma arquitectura y mismas reglas que la Ola 6 de trafico-cli (`odd/tasks/ola-6-tui.md`), adaptadas:

- **T-S1. Cuándo se abre.** `iberdrola` sin argumentos, con stdin y stdout en una terminal, abre la TUI. En una tubería, en CI o bajo un agente imprime la ayuda y **nunca** dibuja.
- **T-S2. Apertura.** Banner a color convertido de una imagen propia a medios bloques con el `tools/img2blocks.go` de trafico-cli (`//go:generate`, tamaños adaptables y cuantización de paleta), el nombre `IBERDROLA-CLI` encima del dibujo, y un **menú de inicio** con descripción de cada opción. `q`, `esc` y `ctrl+c` salen del menú: no es una trampa. **El dibujo es original** (por ejemplo una torre de alta tensión o un contador), sin logo ni colores de Iberdrola.
- **T-S3. Vistas.** `1` Resumen (consumo de hoy y de ayer si hay dato, mes en curso frente al anterior, potencia máxima del mes frente a la contratada, estado de las fuentes), `2` Consumo (día, semana y mes con barras; `←`/`→` cambian de periodo), `3` Periodos (punta, llano y valle del mes), `4` Potencia (máximas por mes frente a la contratada), `5` Contador (lectura instantánea y estado del ICP bajo petición con `r`, respetando el límite de 15 minutos y mostrando cuándo se puede volver a pedir), `6` Facturas (lista y detalle con `enter`), `?` Ayuda. Con `esc` se vuelve al menú.
- **T-S4. Estilo.** Ventana con borde redondeado ensamblado a mano con anchura exacta medida en celdas, barra de título con vista, suministro (alias y CUPS enmascarado) y fuente, y barra de atajos al pie que se degrada por prioridad (`q salir` nunca desaparece). Las pantallas de datos muestran un recorte nítido del banner, no una versión encogida. Paleta oscura propia con dos acentos.
- **T-S5. Selector de suministro.** `s` abre la lista de suministros por alias; la elección sobrevive al cambio de vista y aparece en la barra de título.
- **T-S6. Carga.** Cada vista carga en una goroutine con indicador y error legible (incluido `auth_required`: "ejecuta `iberdrola auth login` en otra terminal"). La interfaz nunca se bloquea esperando a la red.
- **T-S7. Misma fuente de verdad.** La TUI lee por `internal/app`, igual que la CLI, el MCP y las vigilancias. Ninguna consulta, parser ni cálculo de periodos propio.
- **T-S8. Privacidad.** La TUI tampoco muestra el CUPS completo salvo con `--show-cups`, y nunca pide ni muestra contraseñas.
- **T-S9. Verificación.** Tests del modelo de Bubbletea sin terminal (teclas, vistas, selección, estados de carga y error) y una grabación VHS (`assets/demo.tape`) que **se mira**: la interfaz se ve, no se supone. El GIF va al README.
- **T-S10. Compilación.** `CGO_ENABLED=0` y los tres targets del release siguen compilando.

---

## 6. Contrato para agentes

### 6.1 Salida

```json
{
  "schema_version": 1,
  "supply": {"alias": "casa", "cups_masked": "ES0021…AB1F"},
  "by": "day",
  "points": [
    {"start": "2026-11-17T00:00:00+01:00", "end": "2026-11-18T00:00:00+01:00", "kwh": "11.420", "status": "real"}
  ],
  "totals": {"kwh": "74.180"},
  "meta": {"source": "datadis", "fetched_at": "2026-11-28T17:40:00+01:00", "data_through": "2026-11-23T23:59:59+01:00", "stale": false, "not_affiliated": true},
  "warnings": []
}
```

Energía y dinero como cadenas decimales. Fechas ISO 8601 con zona.

### 6.2 `schema`

`iberdrola schema consumption` imprime el JSON Schema. Los esquemas viven en `schemas/` y se embeben (como `schemas/embed.go` en trafico-cli). Los tests validan la salida real contra ellos.

### 6.3 Errores y códigos de salida

```json
{"error": {"type": "profile_insufficient", "message": "Tu usuario de i-DE es de perfil Consulta; para descargar datos hace falta el perfil Avanzado.", "exit_code": 3, "source": "ide"}}
```

| Código | Tipos | Significado |
|---|---|---|
| 0 | | Éxito (también con advertencias o datos parciales; mira `warnings` y `meta.data_through`) |
| 1 | `internal` | Error inesperado |
| 2 | `usage`, `source_unsupported`, `cancelled`, `confirmation_required` | Argumentos inválidos, cancelado, falta `--yes` en un borrado local |
| 3 | `auth_required`, `auth_failed`, `profile_insufficient`, `second_factor_required` | Sin sesión, credenciales malas, perfil sin permisos, la fuente pide doble factor |
| 4 | `not_found`, `data_not_available` | Suministro inexistente; el periodo pedido aún no tiene datos |
| 5 | `upstream_unavailable`, `rate_limited`, `blocked` | La fuente falla, limita o bloquea |
| 6 | `network` | Sin red y sin caché |
| 7 | `api_changed` | Respuesta con forma inesperada. Mensaje con enlace a issue prellenada |
| 130 | | Interrumpido |

A diferencia de trafico-cli, aquí **sí** hay código 3: hay autenticación.

### 6.4 Skill embebida

```markdown
---
name: iberdrola
description: Consultar el consumo eléctrico, la potencia máxima, el contador y el ICP de un suministro con la CLI iberdrola (fuentes Datadis e i-DE).
---

# iberdrola

## Reglas
- Usa --json. Cita la fuente y meta.data_through en tu respuesta.
- Si un día no está completo (P-08), dilo; no lo sumes como completo.
- Las horas "missing" no son consumo cero.
- No recomiendes cambiar tarifa ni potencia: presenta las cifras.
- Nunca pidas ni repitas contraseñas. Si el error es auth_required, dile al usuario que ejecute `iberdrola auth login` en su terminal.
- No muestres el CUPS completo salvo que el usuario lo pida.
- Si el error es rate_limited o blocked, para.

## Recetas
- Semana pasada: `iberdrola consumption --supply casa --from <lunes> --to <domingo> --by day --json`
- Punta, llano y valle: `iberdrola consumption periods --supply casa --month <AAAA-MM> --json`
- Potencia: `iberdrola power max --supply casa --year <AAAA> --json`
```

### 6.5 Recetas también como prompts MCP

Las tres recetas de 6.4 se publican como prompts MCP (`mi-semana`, `punta-llano-valle`, `potencia`), igual que en trafico-cli.

### 6.6 Servidor MCP

Mismo diseño que `trafico mcp` (ver `docs/mcp.md` de trafico-cli), con el SDK oficial `github.com/modelcontextprotocol/go-sdk`, por stdio, sin puerto ni token:

| Herramienta | Equivale a |
|---|---|
| `suministros` | `supply list --json` |
| `consumo` | `consumption --json` (con `by`, `from`, `to` como instantes RFC3339) |
| `periodos` | `consumption periods --json` |
| `comparar_consumo` | `consumption compare --json` |
| `potencia_maxima` | `power max --json` |
| `lectura_contador` | `meter now --json` (con el límite de 2.4) |
| `estado_icp` | `icp status --json` |
| `estado_fuentes` | `sources status --json` |

Reglas:

- **S1.** Cada herramienta llama a la misma función de `internal/app` que el comando. Nada de lógica propia del MCP.
- **S2.** Cada resultado es el mismo JSON que `--json`.
- **S3.** Registro con marca `Mutating` por herramienta; v1 no expone ninguna que escriba, y un test sobre el `tools/list` real lo comprueba. Candidatas futuras, documentadas y no implementadas: rearme del ICP, envío de lectura.
- **S4.** **No hay herramienta de login.** Si falta sesión, la herramienta devuelve `isError` con `auth_required` y el texto "ejecuta `iberdrola auth login` en tu terminal". Las credenciales nunca pasan por el protocolo.
- **S5.** `bill download` no se expone en el MCP (escribe archivos en disco). Las herramientas de facturas son de lectura y devuelven el mismo JSON que `--json`.
- **S6.** Esquemas como resources (`iberdrola://schemas/<nombre>`) y recetas como prompts.
- **S7.** `docs/mcp.md` explica que **el cliente MCP sí recibe tus datos** (y con ellos, el proveedor del modelo que uses). Es decisión del usuario; el README lo dice en claro.

---

## 7. Configuración y almacenamiento

| Qué | Dónde | Permisos |
|---|---|---|
| Config (preferencia de fuentes, alias, sinks, umbrales) | `$XDG_CONFIG_HOME/iberdrola-cli/config.toml` | `0600` |
| Credenciales | Llavero del sistema (`99designs/keyring` o equivalente pure Go, D-04) | Del sistema |
| Tokens de sesión | Llavero; si no hay llavero, `$XDG_STATE_HOME/iberdrola-cli/session` cifrado con aviso en `doctor` | `0600` |
| Base de datos (vigilancias, eventos, caché de series) | `$XDG_DATA_HOME/iberdrola-cli/iberdrola.db` | `0600` |
| Caché de respuestas | `$XDG_CACHE_HOME/iberdrola-cli/` | `0600` |

`cache clear` y `auth logout --all` borran todo lo local. El README explica qué se guarda y dónde.

---

## 8. Arquitectura

### 8.1 Stack (el de trafico-cli)

Go 1.26 · `cobra` · `go-toml/v2` · `modernc.org/sqlite` (sin cgo) · `bubbletea` · `lipgloss` · `charmbracelet/x/ansi` · `modelcontextprotocol/go-sdk` · `shopspring/decimal` · llavero (D-04) · GoReleaser · `install.sh` con verificación de SHA-256 · MIT. `CGO_ENABLED=0` en todo el árbol.

### 8.2 Capas

```
cmd/iberdrola/        entrada
internal/cli          cobra y render (delgada)
internal/mcp          servidor MCP (presentación para agentes, como en trafico-cli)
internal/tui          TUI con Bubbletea y Lipgloss (presentación interactiva, como en trafico-cli)
internal/app          única puerta de consultas: la usan CLI, MCP y vigilancias
internal/source/datadis   HTTP y parseo de Datadis
internal/source/ide       HTTP y parseo de i-DE
internal/source           interfaz común (Supplies, Consumption, MaxPower, ...) y cliente HTTP cortés
internal/auth         llavero, sesión, redacción de secretos
internal/model        contrato (tipos y decimal)
internal/tariff       periodos 2.0TD (puro, riesgo alto)
internal/output       JSON, errores, códigos, procedencia
internal/store        SQLite
internal/watch        vigilancias y sinks
internal/config       XDG y TOML
internal/agentdocs    SKILL.md embebida
```

Reglas de dependencia (se comprueban con un test de arquitectura, ARCH-01):

- Solo `internal/source/...` hace HTTP. Solo cada subpaquete conoce el formato de su fuente.
- `internal/cli`, `internal/mcp` e `internal/tui` no importan `internal/source`; pasan por `internal/app`. `internal/tui` tampoco importa `internal/cli`.
- `internal/tariff` y `internal/model` no importan `net/http`, `os` ni `time.Now`.
- `internal/auth` es el único que toca el llavero.

### 8.3 Estructura del repositorio

```
iberdrola-cli/
  cmd/iberdrola/
  internal/...                       (8.2)
  schemas/                           JSON Schemas embebidos
  docs/ARRANQUE.md  docs/feature-map.md  docs/fuentes.md  docs/tarifas.md
  docs/mcp.md  docs/cli-spec.md  docs/legal.md  docs/adr/
  odd/backlog.md  odd/tasks/  odd/reviews/_template.md  odd/reviews/README.md
  evals/skills/                      evals de la skill (AGENTS.md §7)
  testdata/datadis/ testdata/ide/ testdata/tariff/ testdata/render/
  assets/banner/banner.png  assets/demo.tape  assets/*.gif
  tools/img2blocks.go                (copiado de trafico-cli)
  scripts/check.sh  scripts/require_review.sh  scripts/scrub-fixtures.sh  scripts/test-install.sh
  .github/workflows/ci.yml  .github/workflows/release.yml
  .goreleaser.yaml  install.sh  Makefile  AGENTS.md  LICENSE  README.md  CHANGELOG.md
```

---

## 9. Calidad y tests

- **Fixtures reales anonimizadas** de cada fuente, capturadas en los spikes. `scripts/scrub-fixtures.sh` sustituye CUPS, DNI/NIE, IBAN, nombres, direcciones, correos y tokens. **Un test recorre `testdata/` y falla si encuentra algo con forma de CUPS (`ES` + 16 dígitos + 2 letras), DNI/NIE, IBAN o JWT.**
- **Servidor falso** por fuente (`httptest`) que reproduce login, sesión caducada, 429, 403, captcha, perfil insuficiente y cambios de forma.
- **Golden** de texto legible y de JSON, como en trafico-cli (`make golden`), a 100 y 60 columnas, con y sin color, UTF-8 y ASCII.
- **Ancho:** test que renderiza cada salida legible y cada pantalla de la TUI de 40 a 140 columnas y falla si una línea se sale (medido en celdas).
- **TUI:** tests del modelo sin terminal y grabación VHS revisada a ojo en cada tarea de TUI.
- **Casos de referencia** de `internal/tariff` en `testdata/tariff/`, incluidos los dos cambios de hora y un festivo nacional. No se editan para que pase un test.
- **Redacción:** test que provoca cada error con credenciales sintéticas y comprueba que ningún secreto aparece en stdout, stderr ni en el JSON de error.
- **MCP:** sesiones sobre el transporte en memoria del SDK; test de paridad de contrato (mismo JSON que `--json`), como `contract_parity_test.go` de trafico-cli.
- **Live:** `make live` (`IBERDROLA_LIVE=1 go test -tags live ./...`) solo en local con tus credenciales. **No hay job nocturno en GitHub con credenciales personales** (D-05).

---

## 10. Flujo de trabajo: ODD y RDD en gentle-shell (Pi)

### 10.1 Piezas

- **gentle-ai** configura el agente con Engram, skills, ODD y RDD. **gentle-shell** es el espacio de trabajo de Pi (paquete npm `gentle-pi`).
- **ODD:** Authorize, Explore, Resolve uncertainty, Classify, Track (antes de la primera escritura), Implement, Close. Tareas grandes con `odd/tasks/<id>-<slug>.md`, copia en Engram `odd/<feature>/tasks`.
- **RDD:** activo (`gentle-ai review mode status`); la profundidad la decide el riesgo del cambio congelado.
- **Riesgo alto en este proyecto:** `internal/auth`, `internal/tariff`, cada `internal/source/...` y `internal/mcp` (superficie hacia el agente). Llevan verificador independiente además del review gate.
- El bucle de AGENTS.md (§1) es la forma concreta de Implement y Close: reproducir, verificar ejecutando el binario y adjuntar evidencia.

Comprueba versiones en H-01 y déjalas en `docs/adr/0001-workflow.md`, como el ADR 0002 de trafico-cli.

### 10.2 Plantilla de documento de funcionalidad

La de trafico-cli (`odd/tasks/`), con una sección añadida: **"Cómo se verificará en el binario"** (comandos exactos y qué se espera ver).

### 10.3 Review gate

Igual que trafico-cli: subagente de contexto limpio y solo lectura, informe en `odd/reviews/<ID>.md` con las cabeceras exactas `## Hallazgos` y `## Veredicto` (el CI las comprueba), una ronda de correcciones, refactores a `odd/backlog.md` como `REF-<n>`. Orden de revisión:

1. Corrección.
2. **P-06 (credenciales), P-07 (datos personales), P-02 (solo lectura), P-04 (fidelidad), P-08 (frescura).**
3. Contrato JSON, códigos de salida, paridad MCP; salida legible y TUI: ancho, estados con símbolo, ASCII, horas sin dato como hueco y nunca como cero.
4. Zonas horarias y cambios de hora.
5. Simplicidad y duplicación.
6. Tests: ¿fixture real anonimizada? ¿caso de referencia?
7. Evidencia de verificación en el binario (AGENTS.md §1): sin evidencia, no hay aprobado.

### 10.4 Git (como trafico-cli, ADR 0002)

| Rama | Quién escribe | Regla |
|---|---|---|
| `main` | solo tú | **Rama por defecto.** Protegida. Solo releases. El agente nunca pushea ni mergea aquí |
| `dev` | el agente, vía PR | Integración; todo el trabajo aterriza aquí primero |
| `ib/<id>-<slug>` | el agente | Una tarea por rama, desde `dev` |
| `fix/<slug>` | el agente | Corrección sin ID |

Ciclo: `git checkout dev && git pull --ff-only` → rama → commits (Conventional Commits con ID, en inglés) → `git rebase dev` → push → `gh pr create --base dev` → `gh pr merge --rebase --delete-branch` **solo con el CI en verde**. Nunca `--force` a ramas compartidas ni `--no-verify`. `dev` a `main` es siempre decisión tuya.

---

## 11. AGENTS.md

Va en archivo aparte (`AGENTS.md`), adaptado de tu plantilla de verificación primero y unido a ODD y RDD. Es el único manual de agentes del repositorio: no se mantiene un `CLAUDE.md` espejo.

---

## 12. CI con GitHub Actions

Copia de `.github/workflows/ci.yml` de trafico-cli con estos cambios:

- **check** (Linux, macOS, Windows): `make check` → `scripts/check.sh` (gofmt, build, vet, staticcheck, govulncheck, tests). Se añade al script: test de arquitectura, test de fixtures sin datos personales, linter anti-float y comprobación de que `docs/cli-spec.md` coincide con el binario.
- **review-report**: `scripts/require_review.sh` con los prefijos de este proyecto: `H|SPIKE|OPS|CORE|ARCH|AUTH|SRC|MODEL|TAR|CMD|MCP|TUI|WATCH|STORE|AGENT|EVAL|QA|REL|REF|CHORE`. El título del PR viaja por variable de entorno, nunca interpolado en `run:` (como ya hace trafico-cli).
- **Sin job `live` programado** (D-05).
- **security** semanal: `govulncheck` y revisión de licencias (nada AGPL; GPL solo como referencia leída, nunca copiada: `ideenergy` es GPL-3.0).
- **release.yml**: GoReleaser al etiquetar `v*` en `main`.
- Reglas de protección (H-02): `main` y `dev` exigen PR y `check` en verde; `dev` exige además `review-report`; sin push directo ni force-push.

---

## 13. Riesgos

| Riesgo | Mitigación |
|---|---|
| Las condiciones de uso prohíben el acceso automatizado | H-03 con go/no-go por fuente y condiciones firmadas; Datadis primero porque está pensada para dar acceso; Iberdrola Clientes entra con riesgo asumido y ese riesgo está escrito en `docs/legal.md` |
| i-DE suspende la cuenta (su aviso legal se reserva el derecho de exclusión) | Riesgo asumido en la firma de H-03; cortesía, parar ante 403/429, solo tu cuenta, sin uso comercial |
| Bloqueo de cuenta por uso recurrente | Cortesía (2.4), caché, intervalos mínimos, parar ante 429/403 |
| Fuga de credenciales | Llavero, nunca en config ni logs, sin login por MCP, tests de redacción, riesgo alto en `internal/auth` |
| Fuga de datos personales (CUPS, hábitos de consumo) | P-07, enmascarado por defecto, fixtures anonimizadas con test, avisos sin datos identificativos |
| La API privada cambia sin aviso | Fixtures reales, `api_changed` (código 7), `sources status`, `make live` antes de cada release |
| Doble factor o captcha en el login | `second_factor_required`; nunca automatizar el segundo factor ni resolver captchas |
| Horas faltantes presentadas como cero | `status: missing`, P-04, P-08 |
| Cálculo de periodos erróneo | `internal/tariff` puro, casos de referencia, verificador independiente |
| Interpretación como asesoramiento | P-10, review gate, aviso en README y `doctor` |
| Uso de la marca | Aviso de no afiliación, sin logos, H-03 |
| Copiar código GPL a un proyecto MIT | Se leen `ideenergy` y `oligo` para entender endpoints; no se copia código; la comprobación de licencias en CI |

---

## 14. Backlog

Prefijos: H, SPIKE, OPS, CORE, ARCH, AUTH, SRC, MODEL, TAR, CMD, MCP, TUI, WATCH, STORE, AGENT, EVAL, QA, REL, REF.

### Ola 0: preparación y puerta legal

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| H-01 | Instalar y comprobar gentle-ai y gentle-shell (`gentle-ai doctor`, `review mode status`) | | `docs/adr/0001-workflow.md` con versiones y avisos, como el ADR 0002 de trafico-cli |
| H-02 | Crear el repo con `main` (por defecto) y `dev`; reglas de protección | | Reglas activas y anotadas en el ADR |
| H-03 | **Puerta legal:** hacer tus dos comprobaciones (condiciones de la API de Datadis en tu área privada; condiciones aceptadas al registrarte en i-DE) y anotar fecha y resultado. Las tres filas están firmadas: Datadis go condicionado, i-DE go condicionado, Iberdrola Clientes go con riesgo asumido | | `docs/legal.md` con decisión por fuente y tu firma. Sin firma en una fila, esa fuente no se toca |
| H-04 | Cuentas: registro en Datadis y perfil Avanzado en i-DE (exige copia del DNI o NIE). **El propietario no tiene suministro con estas empresas**: las ejecuta un titular voluntario con consentimiento registrado en `docs/legal.md` §8 (ADR 0002) | H-03 | Las dos funcionan en la web (o anotado cuál no) y el consentimiento está firmado |
| H-05 | Imagen original para el banner de la TUI (dibujo propio o con licencia libre, sin logo ni colores de Iberdrola) | | `assets/banner/banner.png` y su licencia anotada en el README |
| SPIKE-01 | Datadis: documentación oficial, login, token y caducidad, endpoints, retraso real de datos, límites; capturar respuestas | H-03, H-04 | `docs/fuentes.md#datadis`, `testdata/datadis/` anonimizado |
| SPIKE-02 | i-DE: login, sesión, contratos, consumo, potencias, lectura instantánea (tiempo de respuesta real), estado ICP; captcha o doble factor | H-03, H-04 | `docs/fuentes.md#ide`, `testdata/ide/` anonimizado |
| SPIKE-03 | Iberdrola Clientes: ¿hay API usable? login, facturas, PDF, doble factor. Entra con riesgo asumido (D-11), no con permiso escrito | H-03, H-04 | `docs/fuentes.md#clientes` con decisión: entra o no |
| SPIKE-04 | Periodos 2.0TD, fines de semana y festivos nacionales; 10 casos de referencia a mano | | `docs/tarifas.md` y `testdata/tariff/` revisados por ti |

### Ola 1: núcleo

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| OPS-01 | Esqueleto copiado de trafico-cli: Makefile, `scripts/check.sh`, `require_review.sh` (prefijos nuevos), CI, GoReleaser, `install.sh`, `odd/`, `AGENTS.md` | H-02 | `make check` verde en los tres SO; PR de prueba hacia `dev` mergeado por el agente |
| CORE-01 | Salida legible con todas las reglas de 5.2 (tablas, barras, estados con símbolo, ancho adaptable, ASCII, `NO_COLOR`, paleta propia) y `--json`, sobre de error, códigos (6.3), procedencia | OPS-01 | Golden a 100 y 60 columnas, con y sin color, UTF-8 y ASCII; test de ancho de 40 a 140; stdout limpio |
| CORE-02 | Config XDG, permisos, escrituras atómicas | OPS-01 | Tests con HOME temporal |
| AUTH-01 | Llavero, `auth login/status/logout`, sesión, redacción de secretos (riesgo alto) | CORE-02 | Tests de redacción; verificador independiente |
| ARCH-01 | Restricciones duras como tests: grafo de importaciones (8.2), anti-float, sin `fmt.Print` fuera de `internal/output`, fixtures sin datos personales | OPS-01 | Cada regla tiene un test que falla con un ejemplo malo |
| OPS-02 | Review gate en CI y `docs/feature-map.md` inicial | OPS-01 | PR con ID sin informe falla |

### Ola 2: consumo (Datadis)

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| MODEL-01 | Modelo de 4.1 a 4.3 con decimal y esquemas | CORE-01 | Esquemas en `schemas/` validan los golden |
| SRC-01 | Cliente Datadis con cortesía, caché y errores (riesgo alto) | SPIKE-01, AUTH-01, MODEL-01 | Servidor falso: 429, token caducado, día no disponible |
| TAR-01 | Periodos 2.0TD (riesgo alto) | SPIKE-04, MODEL-01 | Casos de referencia en verde, cambios de hora incluidos |
| CMD-01 | `supply`, `consumption`, `consumption periods`, `consumption compare`, `power max`, `sources status` | SRC-01, TAR-01 | Golden; verificación en el binario con fixtures |

### Ola 3: i-DE

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| SRC-02 | Cliente i-DE: sesión, contratos, consumo, generación, potencias (riesgo alto) | SPIKE-02, AUTH-01 | `profile_insufficient` y `second_factor_required` probados; campos bancarios descartados |
| SRC-03 | Lectura instantánea y estado ICP con límite de 15 minutos | SRC-02 | Una segunda llamada antes de tiempo devuelve la anterior marcada como caché, sin red |
| CMD-02 | `meter now`, `icp status`; i-DE como alternativa en `consumption` y `power max` | SRC-03, CMD-01 | Golden |

### Ola 4: facturas (activa: Iberdrola Clientes entra con riesgo asumido, D-11)

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| SRC-04 | Cliente Iberdrola Clientes: facturas (riesgo alto) | SPIKE-03, AUTH-01 | Sin IBAN ni dirección en el modelo |
| CMD-03 | `bill list/show/download` | SRC-04 | Golden; `download` respeta `--out` y no sobrescribe sin `--yes` |

### Ola 5: vigilancias

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| STORE-01 | SQLite: vigilancias, eventos, caché de series | CORE-02 | Migraciones; sin CUPS en claro |
| WATCH-01 | `watch add/list/remove/check/run`, eventos de 5.3, sinks y ventanas | STORE-01, CMD-01 | Un cambio simulado produce exactamente un evento; el aviso no lleva CUPS, dirección ni titular |
| WATCH-02 | `watch service install/uninstall/status` | WATCH-01 | Linux y macOS sin restos |

### Ola 6: agentes y MCP

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| AGENT-01 | `skills get`, `schema`, `doctor` completo, `docs spec` | Olas 2 a 4 | `docs/cli-spec.md` generado y comprobado en CI |
| MCP-01 | `iberdrola mcp` por stdio con el SDK oficial; registro con `Mutating` (riesgo alto) | AGENT-01 | Handshake real; test de que v1 no expone escrituras |
| MCP-02 | Herramientas de 6.6 sobre `internal/app` | MCP-01 | Test de paridad de contrato con `--json`; `auth_required` como `isError` |
| MCP-03 | Prompts y resources; `docs/mcp.md` con configuración de Claude Code, Codex, Cursor, Pi y aviso de privacidad (S7) | MCP-02 | `prompts/list` y `resources/list` en un test de sesión |
| EVAL-01 | Eval de la skill y del MCP según AGENTS.md §7 | MCP-03 | Informe en `evals/skills/` con nota por rúbrica y juez de otro modelo |
| AGENT-02 | README (inglés, como trafico-cli) con aviso de no afiliación, privacidad y demos | EVAL-01 | Revisado por ti |

### Ola 7: TUI (5.4)

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| TUI-01 | Dependencias (bubbletea, lipgloss, ansi), enganche en `cmd/iberdrola` solo con TTY, tema, marco con anchura exacta y barra de atajos degradable | CMD-01 | Sin TTY imprime la ayuda; test de marco de 40 a 140 columnas; `CGO_ENABLED=0` |
| TUI-02 | Banner original con `tools/img2blocks.go`, nombre encima, menú de inicio con descripciones, `q`/`esc`/`ctrl+c` salen, `esc` vuelve al menú | TUI-01, H-05 | Grabación VHS revisada a ojo; sin logo ni colores corporativos |
| TUI-03 | Vistas Resumen, Consumo y Periodos con barras, `←`/`→` entre periodos, carga asíncrona y errores legibles | TUI-01, CMD-01 | Tests del modelo; `auth_required` se ve como mensaje, no como pánico |
| TUI-04 | Vistas Potencia y Contador (límite de 15 minutos visible), selector de suministro `s` | TUI-03, CMD-02 | Tests del modelo; la lectura no se repite antes de tiempo |
| TUI-05 | Vista Facturas con detalle y ayuda `?` | TUI-03, CMD-03 | Tests del modelo |
| TUI-06 | Demo VHS y GIF para el README; recorte nítido del banner en las pantallas de datos | TUI-04 | GIF en `assets/`, revisado por ti |

### Ola 8: publicación

| ID | Tarea | Depende | Criterio de aceptación |
|---|---|---|---|
| REL-01 | GoReleaser, checksums, `install.sh`, `update` | AGENT-02, TUI-04 | `v0.1.0` instalable en una línea desde una release que publicas tú en `main` |
| QA-01 | Pase de arquitectura final; `make live` con tus cuentas; repetir la búsqueda de proyectos existentes | REL-01 | `odd/reviews/QA-01.md` y tareas REF |

**Sugerencia de corte:** `v0.1.0` tras las Olas 1 a 3, el MCP de solo lectura (MCP-01 a MCP-03) y la TUI hasta TUI-04. MCP y TUI se pueden adelantar en paralelo en cuanto exista CMD-01, porque solo dependen de `internal/app` y sus superficies son disjuntas. Las vigilancias en `v0.2.0`. Facturas, solo si se reabre la fuente.

---

## 15. Decisiones abiertas

| ID | Decisión | Recomendación |
|---|---|---|
| D-01 | Comandos en inglés o español | Inglés, salida en español (igual que trafico-cli) |
| D-02 | Nombre del binario | `iberdrola`; si H-03 detecta problema de marca, renombrar antes de publicar |
| D-03 | Fuente preferida para consumo | Datadis primero (sector, multi-distribuidora); i-DE para lectura instantánea, ICP y alternativa |
| D-04 | Biblioteca de llavero | Elegir en AUTH-01 una pure Go que compile con `CGO_ENABLED=0` en los tres SO |
| D-05 | Job nocturno contra las fuentes reales | No en GitHub (exigiría tus credenciales como secreto). `make live` local antes de cada release |
| D-06 | Estimación del importe de la factura en curso | Fuera de la v1 |
| D-07 | Vistas de la TUI | Las de 5.4, Facturas incluida (la fuente entra con riesgo asumido). Buscador por texto como el de provincias de trafico-cli: no hace falta en la v1 (hay pocos suministros) |
| D-08 | ¿Pueden los agentes mergear a `dev`? | Sí, como en trafico-cli (ADR 0002), solo con CI verde e informe de review |
| D-09 | Escrituras por MCP (rearme ICP, lecturas) | Ola futura, con `Mutating: true` y confirmación explícita por llamada |
| D-10 | Modelos de implementador, revisor y verificador | Distintos; el verificador de `auth`, `source` y `tariff`, el más capaz que tengas |
| D-11 | Iberdrola Clientes | **Cerrada el 2026-11-30: entra con riesgo asumido.** Sus condiciones no están publicadas, así que no hay permiso escrito; el propietario decidió asumir el riesgo. Si algún día lee las condiciones dentro de su cuenta, se anotan en `docs/legal.md` y la fila pasa a go condicionado o a no-go |

---

## 16. Prompt de arranque para gentle-shell

```
Lee docs/ARRANQUE.md, docs/legal.md, docs/fuentes.md, docs/tarifas.md y AGENTS.md.
Confirma que docs/legal.md tiene la fila de Datadis con "go" y mi firma, y que he anotado el resultado de leer las condiciones de su API. Si no, para y avísame.
Solo toca i-DE si su fila también lleva mi firma. Iberdrola Clientes entra con riesgo asumido: se puede crear `internal/source/clientes`, pero solo lectura, sin reclamaciones y sin ninguna escritura a la cuenta.

Trabajamos con ODD y RDD: Authorize, Explore, Resolve uncertainty, Classify,
Track, Implement, Close. El bucle de AGENTS.md §1 es obligatorio en cada tarea.

Autorizo la Ola 1 (sección 14). Test-first activo.

Orden:
1. OPS-01, copiando y adaptando lo que ya funciona en trafico-cli.
2. Cuando cierre, en paralelo si las superficies son disjuntas:
   CORE-01, CORE-02 y ARCH-01.
3. Después: AUTH-01 (riesgo alto, verificador independiente) y OPS-02.

Reglas:
- Si la tarea es grande, odd/tasks/<id>-<slug>.md antes de escribir código.
- Ninguna tarea se cierra sin verificar en el binario y adjuntar la evidencia.
- make check en verde y review gate con informe en odd/reviews/<ID>.md.
- Ningún test toca la red ni usa credenciales reales.
- Git: rama ib/<id>-<slug> desde dev, Conventional Commits con el ID, rebase,
  PR contra dev y merge a dev solo con el CI en verde. Nunca main.
- Para y pregunta ante cualquier punto de "Cuándo parar y preguntar".

Al terminar cada tarea: qué cambió, cómo lo verificaste (comandos y salida),
qué dijo la review y el enlace al PR.
```

---

## 17. Fuentes consultadas

- Repositorio de trafico-cli (`github.com/aam9063/trafico-cli`, commit `4e5d19d`): `AGENTS.md`, `docs/mcp.md`, `docs/adr/0002-workflow.md`, `scripts/check.sh`, `odd/reviews/README.md`, `internal/mcp/registry.go`, `.github/workflows/ci.yml`
- [python-oligo (MIT)](https://github.com/hectorespert/python-oligo) · [ideenergy (GPL-3.0)](https://github.com/ldotlopez/ideenergy) · [ha-ideenergy](https://github.com/ldotlopez/ha-ideenergy)
- [pyberdrola en PyPI](https://pypi.org/project/PyBerdrola)
- [datadis (cliente Python)](https://pypi.org/project/datadis) · [ctr-datadis](https://pypi.org/project/ctr-datadis/0.2.1/) · [issue de homeassistant-edata con endpoints de Datadis](https://github.com/uvejota/homeassistant-edata/issues/171)
- [Qué es Datadis (Iberdrola España)](https://www.iberdrolaespana.com/about-us/business-lines/smart-grids-spain/datadis) · [Nota de lanzamiento de Datadis (EDP)](https://espana.edp.com/en/news/spanish-distributors-launch-datadis-a-new-data-platform-customers)
- [Manual de alta de usuario cliente de i-DE (perfiles Consulta y Avanzado)](https://www.i-de.es/socdis/gc/prod/es_ES/contenidos/docs/manual_usuario_cliente.pdf)
- [Datadis en Home Assistant: retraso de los datos y API privada (tecnoyfoto)](https://tecnoyfoto.com/datadis-en-home-assistant)
- [Hilo de la comunidad de Home Assistant sobre i-DE](https://community.home-assistant.io/t/iberdrola-distribucion-i-de-energy-monitor-custom-integration-released/326602)
- Patrón de CLI para agentes: [vodafone-cli](https://github.com/luisgonzaleznf/vodafone-cli), [renfe-cli](https://github.com/luisgonzaleznf/renfe-cli), [repsol-cli](https://github.com/felipe9962/repsol-cli)
- [gentle-ai](https://github.com/Gentleman-Programming/gentle-ai) · [gentle-shell](https://github.com/Gentleman-Programming/gentle-shell)
