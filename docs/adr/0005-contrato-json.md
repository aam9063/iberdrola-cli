# ADR 0005 — Contrato JSON: modelo normalizado y esquemas (MODEL-01)

- **Estado**: propuesto (pendiente del review gate de MODEL-01)
- **Fecha**: 2026-11-30
- **Tarea**: MODEL-01 (`docs/ARRANQUE.md` §12)
- **Relaciona con**: `docs/ARRANQUE.md` §4.1-4.3 (modelo), §6.1-6.2 (salida y `schema`),
  §9 (calidad), §5.2 (reglas duras del repo), P-04, P-07, P-09, P-10, P-11

## Contexto

MODEL-01 define el contrato normalizado que leerán todas las presentaciones (CLI `--json`,
herramienta MCP, vista de TUI) vía `internal/app`. En esta ola no hay comando que lo consuma
(CMD-01 necesita una cuenta real), así que la tarea debe sostenerse sola: tipos, disciplina decimal,
forma JSON, esquemas publicados y **prueba de que los esquemas validan lo que los tipos emiten**.
Lo que se decide aquí congela la forma del contrato del §6.1 antes de que exista el primer productor.

## Decisión

### Tres payloads, envoltorio aparte

`internal/model` lleva los tres payloads del §4.1-4.3: `Supply` (suministro),
`Consumption` (serie + totales) y `MaxPower` (máximas por periodo y año). **El modelo no lleva
`meta`**: `schema_version` y `meta` son del envoltorio de salida de `internal/output` (§6.1),
y los payloads viajan junto a él, no dentro de él. Los comandos componen envoltorio + payload;
los tests componen lo mismo con los tipos reales de `output` y `model`.

Cada payload lleva además su bloque de identidad del suministro (`SupplyRef`: `alias` y
`cups_masked`) y `warnings` a nivel de respuesta, como muestra el §6.1.

### Dirección y titular fuera del modelo

El §4.1 lo dice y es una línea dura de datos personales (P-07): **ni la dirección ni el titular
forman parte del modelo**. El parser debe descartarlos antes de normalizar. Consecuencia:
el CUPS completo vive en su propio campo (`CUPS`), **separado** del enmascarado (`CUPSMasked`,
siempre presente), vacío por defecto y ausente del JSON mientras esté vacío: solo se llena para
atender un `--show-cups` explícito. Hay un test que fija ambas caras.

### Decimales exactos como texto (P-09)

Energía (kWh), potencia (kW) y `ratio` son valores exactos de `shopspring/decimal`
serializados como **cadenas JSON con exactamente tres decimales** (`"0.480"`, nunca `0.48` ni
`0,48`). El dinero, cuando entre (facturas, §4.5), será texto con exactamente dos decimales con el
mismo mecanismo; el tipo de dinero se añade en esa tarea para no crear campos sin consumidor (la
lección de CORE-02: no modelar lo que nada lee).

los tipos (`KWH`, `PowerKW`, `Ratio`) comparten un único lector (`parseFigure`) y un único
escritor (`marshalFigure`/StringFixed) con una regla de fidelidad: **el modelo no redondea**. Un
texto con más de tres decimales se rechaza (`NewKWH("1.2345")` es error): quien redondea es la
fuente, antes de normalizar; el contrato conserva bytes. `MarshalJSON`/`MarshalText` y sus
`Unmarshal*` están definidos a mano porque `decimal.Decimal` expone su propio `MarshalJSON`, que
conserva el exponente (`"1.2"` en vez de `"1.200"`) y rompería la disciplina de escala.

### `missing` nunca es cero (P-04)

Un punto del consumo lleva `status` ∈ `real` / `estimated` / `missing` y **`kwh` es `null` exactamente
cuando `status` es `missing`**. El cero medido existe: `"0.000"` con `status: "real"`. La regla no se
deja solo al comentario: el esquema la impone doble (`if/then` en ambas direcciones) y los tests
fallan si un golden confundiera las dos. En la potencia máxima la pareja equivalente es
`contracted_kw`/`ratio`: si una es `null`, la otra lo es; el esquema lo impone.

### Sellos horarios y cambio de hora

Todas las fechas-hora son RFC 3339 **con el offset del instante** (Europe/Madrid). El modelo no lee
el reloj (pureza de §8.2): recibe `time.Time` ya construidos. El día de 25 horas produce dos puntos
`02:00-03:00`, uno a `+02:00` y otro a `+01:00`; se distinguen por el offset y por su valor, y los
tests fijan que sus bytes son distintos y que ambos validan. Los totales suman solo puntos
`real`/`estimated`: una hora `missing` no contribuye cero.

### `ratio` es una cifra (P-10)

`ratio` es `kw / contracted_kw` redondeado por quien lo deriva (decisión: la capa de llamadas hace
la aritmética derivada, el modelo transporta la cifra ya calculada): por encima de `1.000` la demanda
excede la potencia contratada del periodo. Se presenta como dato, nunca con texto de recomendación.

### Esquemas estrictos, cambio en PR propio (P-11)

`schemas/` lleva un fichero JSON Schema por payload (`supply`, `consumption`, `max-power`), cada
uno **autocontenido** (sin `$ref` cruzados) y draft 2020-12, con `additionalProperties: false` en
todos los objetos, vocabulario cerrado (`enum`) para fuente, `by` y `status`, `schema_version` como
`const: 1`, `not_affiliated` como `const: true`, patrones de escala para los decimales y
`format: date-time` en las fechas (asertado en los tests). `schemas/embed.go` los embebe para que
AGENT-01 los sirva con `iberdrola schema <comando>`. **Cambiar un esquema es un PR propio con
bump de `schema_version`**, y `docs/feature-map.md` actualiza su fila en ese PR.

`schema_version` es propiedad de `internal/output` (`output.SchemaVersion`); los esquemas lo fijan
como `const` para poder validarlo — es duplicación declarada del envoltorio, no una segunda fuente.

### Entrada tolerante, salida estricta

La serialización es determinista (es orden de campos del struct) y estricta: los esquemas rechazan
cualquier campo inventado. El `Unmarshal` es el estándar de `encoding/json`: tolera campos
desconocidos (una fuente publicando `schema_version: 2` no rompe un lector antiguo — lo detecta la
const del esquema, no el decodificador).

### Validador real en tests

Los goldens de `testdata/model/` se validan con **`github.com/santhosh-tekuri/jsonschema/v6 ==
v6.0.3` (licencia MIT)**, una **dependencia solo de test**: aparece solamente en `_test.go` y no se
embarca en el binario ni en la superficie MCP. Se eligió por ser el validador de referencia de la
comunidad Go, sin CGO, y por soportar draft 2020-12 con aserción de `format`. Los mismos tests
 exigen que diez mutaciones deliberadas del golden (campo inventado, `schema_version: 2`,
escala rota, `missing` con valor, `ratio` sin `contracted_kw`, CUPS completo en un payload de datos…)
sean rechazadas: el esquema muerde, no decora.

### Cadena esquema → golden → test

| Esquema | Golden | Tests |
|---|---|---|
| `schemas/supply.schema.json` | `testdata/model/supply.golden.json` | `TestGoldenSupplyByteForByte`, negativa: versión, campo inventado, `not_affiliated`, `data_through` |
| `schemas/consumption.schema.json` | `testdata/model/consumption.golden.json` | `TestGoldenConsumptionByteForByte`, `TestRealZeroIsNotConfusableWithMissing`, negativa: escala, `missing` con valor, `status` fuera de vocabulario, CUPS completo |
| `schemas/max-power.schema.json` | `testdata/model/max-power.golden.json` | `TestGoldenMaxPowerByteForByte`, `TestUnavailableContractedPowerIsNotConfusableWithZero`, negativa: `ratio` sin `contracted_kw` |

El golden de consumo cubre además el cambio de hora de 2025-10-25/26: la hora repetida aparece dos
veces con desplazamientos distintos (`+02:00` y `+01:00`), y un test fija que sus bytes difieren, de
modo que quien lea la serie como instantes ve dos horas y no una. **No** es un día completo de 25
puntos: el golden es una muestra corta que incluye esas dos horas, una hora `missing` y los totales
que las suman. El golden de máxima incluye una entrada con `contracted_kw` `null` y `ratio` `null`.

### Diferido con dueño (CMD-01 y siguientes)

- **Consumidor real**: ningún comando lee estos tipos todavía; CMD-01 ejecuta
  `consumption` contra una cuenta real y añade sus goldens de render.
- **Servir los esquemas**: `iberdrola schema <comando>` es AGENT-01; hoy solo se embeben y se
  validan.
- **Derivación del `ratio`** (y su política de redondeo documentada): la añade la capa de app en su
  tarea; el contrato solo transporta la cifra.
- **Dinero**: tipo `Money*` con escala 2 llega con las facturas (§4.5), no antes.
- **`docs/feature-map.md`**: su tabla exige actualizar el mapa en el MISMO PR por esquema nuevo;
  la superficie de edición de esta tarea no incluía documentación fuera del ADR, así que la fila
  (`Esquema: schemas/*.schema.json`) queda para actualizarla en la primera tarea de esa ola (CMD-01
  o el humano que controle el PR). 
  `docs/ARRANQUE.md` §12 ya fija el criterio "los esquemas validan los golden"
  (MODEL-01 → CORE-01), que es exactamente lo que estos tests prueban.

## Consecuencias

- Todo producer futuro (`internal/app`, CMD-01) compone `output.NewEnvelope(...)` + payload de
  `internal/model` y puede reusar las mismas vistas de los tests como **plantilla documentada**;
  los esquemas convierten cualquier desvío en test rojo.
- La disciplina decimal tiene una sola puerta (`parseFigure`/`marshalFigure`): añadir el tipo de
  dinero en facturas es extender el mismo par, no re-implementarlo.
- El validador entra en `go.mod` como dependencia directa pero solo de test; `go mod tidy` lo
  mantiene en esa categoría y `govulncheck` lo cubre en CI.
- Una hora `missing` y el CUPS completo quedan imposibles de confundir tanto en los tipos
  (campo separado, puntero `nil`) como en el JSON (esquema `if/then`), y los tests lo demuestran con
  bytes, no con intención.

## Correcciones de la revisión (2026-11-30)

- **`cups_masked` tiene patrón, no solo longitud**: `^ES[0-9A-Z]{4}…[0-9A-Z]{4}$` en las tres
  propiedades (suministro y referencias de suministro). Un CUPS completo de 20 a 26 caracteres ya no
  puede pasar por enmascarado, así que un error del productor no puede filtrar el dato por el campo que
  existe precisamente para no filtrarlo.
- **Dos acoplamientos inversos con test**: potencia contratada conocida con `ratio` nulo se rechaza, y
  hora `real` con `kwh` nulo se rechaza. Sin ellos, borrar un brazo de los `if/then` no rompía nada.
- **La fixture enseña procedencia posible**: el máximo de diciembre pasó a noviembre, anterior a
  `data_through`. Una fixture que muestra un dato posterior al run que lo reportó enseña mal a todos los
  productores futuros.
- **«Una entrada por mes y periodo»**, no por periodo: §4.3 manda reparto mensual y el tipo lo permite.

## Añadido de D-13 (2026-11-30): `territory`, sin subir `schema_version`

El propietario decidió soportar Ceuta y Melilla, cuyos periodos son distintos (Circular 3/2020, art. 7.3).
El suministro gana `territory`, obligatorio, con dos valores: `peninsula-balears-canarias` y
`ceuta-melilla`. No se infiere del `distributor` porque la distribuidora no siempre dice la ciudad
autónoma, y un reparto con la tabla equivocada es un número plausible y falso.

**No sube `schema_version`, y la razón está escrita para que no se repita como excusa:** el contrato
nunca se ha publicado —no hay release, no hay consumidor externo, y `v0.1.0` no ha salido— así que la
versión 1 todavía no está congelada frente a terceros. La primera congelación real es la release, y a
partir de ahí un cambio de forma sube la versión y va en su propio PR (P-11). Añadir el campo *ya* es
más barato que añadirlo después con una versión a cuestas.
