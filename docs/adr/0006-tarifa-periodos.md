# ADR 0006 — Reparto punta/llano/valle de la 2.0TD en `internal/tariff` (TAR-01)

- **Estado**: propuesto (pendiente del review gate de TAR-01)
- **Fecha**: 2026-11-30
- **Tarea**: TAR-01 (`docs/ARRANQUE.md` §12)
- **Relaciona con**: `docs/tarifas.md` (SPIKE-04, fuente de la regla), `docs/ARRANQUE.md` §4.6 y §8.2,
  D-12 y D-13 (cerradas en `docs/tarifas.md` §6), los casos de referencia de `testdata/tariff/`

## Contexto

SPIKE-04 dejó escrita la regla del artículo 7.3 de la Circular 3/2020 y diez casos de referencia
calculados a mano, pero ningún código: `internal/tariff` nace en TAR-01. El paquete es puro y de
riesgo alto (§5.4): sin `net/http`, sin `os`, sin `time.Now`, sin `float64` (lo impone el test de
arquitectura y el anti-float de `scripts/check.sh`), con `shopspring/decimal` para kWh (P-09). El
consumidor real llega después con CMD-01, así que la API se congela aquí antes de que exista la
primera llamada.

## Decisión

### La API: una función clasificadora y una sumatoria

```go
func PeriodOf(instant time.Time, territory Territory) (Period, error)
func Split(points []Point, territory Territory) (Summary, error)
```

- `Point{At time.Time; KWH model.KWH}`: el llamante pasa **instantes reales** (con el offset que
  reportó la fuente) y el kWh exacto ya normalizado por `internal/model`. El paquete no lee un
  reloj: no hay `time.Now` en ninguna rama, y una hora sin dato (P-04) es simplemente un punto que
  el llamante no pasa.
- `PeriodOf` responde el periodo de una hora local exacta de Europe/Madrid; `Split` clasifica cada
  punto, los ecoa en `Summary.PerPoint` en el orden de entrada, y devuelve totales por periodo
  (`Punta`, `Llano`, `Valle`, `Total`, todos `model.KWH`) y el recuento de horas con dato por
  periodo (`Hours`, un mapa con las tres claves siempre presentes). Con `Split`, CMD-01 obtiene
  tanto el reparto por punto (lo que pintará la serie y la TUI) como los totales (lo que pintará la
  tabla de `consumption periods`); un rango es el trozo de serie que el llamante recorte.
- `Territory` es un alias de `model.Territory` (D-13): los dos valores del modelo,
  `peninsula-balears-canarias` y `ceuta-melilla`, y nunca se infiere; un valor fuera de esos dos es
  error, no una conjetura (ese rechazo vive en `model.Territory.IsKnown`, que el paquete reusa y
  sus tests pinchan además a nivel del paquete). El paquete consume el tipo del modelo en vez de
  definir el suyo: `internal/app` entrega el territorio del suministro tal cual, sin tabla de
  traducción. Nota de ejecución: la tarea nació de `dev` con `model.Territory` aún sin fusionar y
  el resto de la ola lo integró a mitad de tarea; el diseño siguió la regla de `docs/tarifas.md`
  §6 («`internal/tariff` lo consume»), no la de una segunda constante gemela.
- Errores por diseño, no silencios: instante cero, instante que no es hora local exacta
  (minuto/segundo/nanosegundo en cero tras normalizar a Madrid), instante duplicado (sumaría su kWh
  dos veces) y territorio desconocido devuelven error. El tipo de retorno plano hace viruta
  cualquier total inventado.

### Horas de reloj local, no UTC

La tabla del artículo 7.3 habla de horas del día **local** («P1: 10 h-14 h / 18 h-22 h…»), y el
calendario legal de las dos tablas es Europe/Madrid: Canarias y Ceuta/Melilla comparten el mismo
reloj CET/CEST. Clasificar en UTC desplazaría la punta dos horas al verano (offset `+02:00`), que es
justamente el número plausible y falso que la regla quiere evitar. Por eso la API recibe
`time.Time` con el offset real del instante y clasifica con `t.In(madrid)`:

- el día de 23 horas produce horas locales 00, 01, 03…23 (la 02:00 no existe) y el de 25 produce la
  02:00 dos veces con offsets distintos; ambos días caen en domingo, así que **no hay ningún caso
  especial por cambio de hora en el código**: el domingo entero es valle (23.000 o 25.000 kWh si
  llega 1 kWh por hora), y lo único variable es el recuento, que sale de los puntos que el parser
  entrega. Los casos TAR-08 y TAR-09 fijan exactamente eso.
- los instantes no vienen del reloj del sistema: el test deriva los instantes de las fechas de los
  casos con la base tz que el propio binario lleva embebida.
- el paquete importa en blanco `time/tzdata`: la base de zonas va dentro del binario, así que
  Europe/Madrid resuelve igual en Windows, Linux y macOS sin ficheros del sistema y sin red. Se
  carga una vez (`sync.Once`) y un fallo es un error explícito de las llamadas, no un `panic`.

### La mesa de festivos es un dato, no un `if` disperso

Los nueve festivos nacionales de fecha fija (1 y 6 de enero, 1 de mayo, 15 de agosto, 12 de octubre,
1 de noviembre, 6 y 8 de diciembre y 25 de diciembre, D-12) viven en una única tabla
`nationalFixedHolidays` de `holidays.go`, y hay una función de lectura pública:

```go
type NationalFixedHoliday struct{ Name string; Month time.Month; Day int }
func NationalFixedHolidays(year int) []NationalFixedHoliday  // copia, no la tabla viva
```

Razones:

- **D-12 es literal y está en la norma, no en la tabla**: el artículo excluye «los festivos
  sustituibles y los que no tienen fecha fija», así que el Viernes Santo (fecha móvil) y el
  traslado de un festivo que cae en domingo (7 de diciembre de 2026) son laborables. Los casos
  TAR-11 y TAR-12 lo fijan, y el clasificador no contiene ninguna alusión a Pascua ni a traslados.
- **actualizarla cada año es un cambio de dato, con su review**: si una resolución del BOE mueviese
  algún festivo nacional de fecha fija, se edita la tabla junto a su test y con `docs/tarifas.md`
  delante; los nueve puntos son posiciones fijas del calendario, idénticas cualquier año, de modo
  que el parámetro `year` mantiene explícito el contrato con la resolución anual en vez de
  esconderlo. La copia evita que un llamante contamine la tabla del proceso.
- Un test recorre la tabla entera para cada año usado y comprueba las nueve fechas una a una, así
  que un añadido accidental que cambiara un festivo salta en rojo.
- Los festivos autonómicos y locales **no** son valle y no existe ningún sitio donde colarlos: es
  la trampa que el caso TAR-12 (lunes del traslado laborable) y la regla del §2 de `docs/tarifas.md`
  cierran.

### Reuso del tipo decimal, no una segunda aritmética

El kWh viaja y se suma con `model.KWH` (P-09): el paquete no define su propio decimal. Los
acumuladores se siembran con `decimal.NewFromInt(0)` para que un conjunto vacío reporte
exactamente `0.000` con tres decimales y no dependa del valor cero del tipo subyacente. El test
`TestZeroValueTotals` lo fija.

## Consecuencias

- CMD-01 tiene una sola puerta (`internal/app` → `Split`) y los totales y los períodos por punto
  salen de la misma llamada; el render no reparte nada.
- El mapa de funcionalidades necesita su fila de `consumption periods` cuando exista el comando;
  añadir el comando es actualizar `docs/feature-map.md` en el mismo PR (regla de §3 de `AGENTS.md`).
- El paquete queda determinista y archtestable: ni red, ni reloj, ni coma flotante; la pureza la
  comprueba `internal/arch` y la escala decimal la comprueba el anti-float de `scripts/check.sh`.

## Diferido con dueño

- **El término de dinero**: los precios por periodo (peajes y cargos) no entran aquí; el kWh se
  reparte, no se factura. El dinero exacto con escala 2 llegará al modelo con las facturas (§4.5).
- **La tarifa de autoconsumo 2.0TDA**: grava la energía autoconsumida con sus propios términos
  (art. 6.3.a) y no se suma al consumo de red sin decirlo; si llega, será un campo y una decisión
  suyos, no un reparto extra de este paquete.
- **El término de potencia de la 2.0TD** (art. 7.4: dos periodos, punta-llano agrupando P1 y P2):
  es otro cálculo sobre la potencia máxima, no un uso de esta tabla por horas; llegaría con
  `power max` y su comparación con la contratada, en su tarea.
- **El agrupado por día/mes** de la serie: `Split` es plano sobre puntos; el per-día y per-mes lo
  compone la capa de app (o una helpers futura del mismo paquete cuando haya un consumidor real,
  no antes).
