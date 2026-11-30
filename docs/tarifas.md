# Periodos horarios de la tarifa 2.0TD (SPIKE-04)

> **Estado: implementado en TAR-01, pendiente de la revisión del propietario.** Los casos de
> referencia están en `testdata/tariff/`. Este documento es la regla; `internal/tariff` la
> implementa tal como está aquí (ver Tareas TAR-01 en `docs/ARRANQUE.md` §12).

## 1. La regla vigente

Fuente primaria: **Circular 3/2020, de 15 de enero, de la CNMC**, por la que se establece la
metodología para el cálculo de los peajes de transporte y distribución de electricidad (BOE núm. 21,
24/01/2020; `BOE-A-2020-1066`), texto consolidado con última actualización de 05/02/2025,
<https://www.boe.es/buscar/act.php?id=BOE-A-2020-1066>. El reparto por periodos está en su **artículo
7.3**, que dice así:

> «3. Discriminación horaria de tres periodos: La discriminación horaria de tres periodos será de
> aplicación al término de energía del peaje 2.0 TD.
> La discriminación horaria de tres periodos diferencia las horas del año en tres periodos horarios:
> periodo 1 (punta), periodo 2 (llano) y periodo 3 (valle). Se consideran horas punta, llano y valle
> las siguientes:
> Invierno y verano (lunes a viernes laborables)
> — Península, Illes Balears y Canarias — Ceuta y Melilla —
> P1: 10 h-14 h / 18 h-22 h — 11 h-15 h / 19 h-23 h
> P2: 8 h-10 h / 14 h-18 h / 22 h-24 h — 8 h-11 h / 15 h-19 h / 23 h-24 h
> P3: 0 h-8 h — 0 h-8 h
> Se consideran como horas del periodo 3 (valle) todas las horas de los sábados, domingos, el 6 de
> enero y los días festivos de ámbito nacional, definidos como tales en el calendario oficial del año
> correspondiente, con exclusión tanto de los festivos sustituibles como de los que no tienen fecha
> fija.»

Traducido a lo que tiene que implementar la CLI, para la Península, Illes Balears y Canarias:

| Periodo | Lunes a viernes laborables | Sábados, domingos y festivos nacionales |
|---|---|---|
| **P1 punta** | 10:00–14:00 y 18:00–22:00 | — |
| **P2 llano** | 08:00–10:00, 14:00–18:00 y 22:00–24:00 | — |
| **P3 valle** | 00:00–08:00 | 00:00–24:00 |

En un día laborable salen **8 horas de punta, 8 de llano y 8 de valle**. Es la comprobación más barata
que tiene el implementador, y es el caso `TAR-01`.

Los mismos periodos rigen para los **cargos**, porque el Real Decreto 148/2021 (art. 4) reenvía a la
definición del artículo 7 de la Circular 3/2020 (`BOE-A-2021-4239`). Peajes y cargos cambian de precio
por periodo, no de periodo.

## 2. Qué días son valle

Solo tres casos, y con letra pequeña:

1. **Sábados y domingos**, todo el día, sin excepciones.
2. **El 6 de enero**, citado expresamente en el artículo, caiga en el día que caiga.
3. **Los festivos de ámbito nacional del calendario oficial del año**, con dos exclusiones literales:
   los **sustituibles** y los que **no tienen fecha fija**.

Consecuencias que no son obvias y que conviene tener escritas:

- Un festivo **autonómico o local no es valle**. Sigue el horario de laborable. Es el error más fácil
  de colar en un test hecho de memoria.
- **El 24 y el 31 de diciembre no son festivos nacionales** y la Circular no los menciona. Son
  laborables con reparto normal: caso `TAR-07` (24 de diciembre). Quien implemente "valle a partir de
  las 14:00 en Nochebuena" está inventando una regla que no está en la norma.
- El calendario que manda es el del año, no una lista fija en el código: para 2026, la **Resolución de
  17 de octubre de 2025, de la Dirección General de Trabajo** (`BOE-A-2025-21667`,
  <https://www.boe.es/diario_boe/txt.php?id=BOE-A-2025-21667>) fija las fiestas laborales. Sus fiestas
  nacionales no sustituibles son: 1 y 6 de enero, 3 de abril (Viernes Santo), 1 de mayo, 15 de agosto,
  12 de octubre, 7 y 8 de diciembre y 25 de diciembre.

## 3. El cambio de hora

No hay ninguna regla publicada sobre cómo repartir la hora que falta (último domingo de marzo, 23
horas) o la que se repite (último domingo de octubre, 25 horas). Se buscó en el texto consolidado de la
Circular 3/2020 y en el del RD 148/2021: no aparece "cambio de hora", "horario de verano", "23 horas"
ni "25 horas". **No se inventa una regla.**

Lo que sí se deduce de la norma, y resuelve el problema en la práctica: el cambio de hora en la Unión
Europea cae **siempre en domingo**, y los domingos son valle entero. Por tanto esos días no tienen
reparto que discutir: **23 horas de valle o 25 horas de valle**, y lo único que hay que hacer bien es
el recuento, no la asignación. Los casos `TAR-08` y `TAR-09` fijan exactamente eso.

Lo que queda abierto y es cosa del parser, no de `internal/tariff`: representar los instantes de esos
dos días (offsets `+01:00`/`+02:00`, hora repetida) es responsabilidad de `internal/model` (MODEL-01).
Los casos de referencia no enumeran horas en esos dos días justo para no inventar offsets: el test
de referencia de TAR-01 deriva cada instante de la fecha y del recuento (`hours_in_day`) con el
calendario Europe/Madrid real, la misma base tz que carga el propio paquete; los ficheros quedan sin
tocar y sus expectativas escritas a mano (23 y 25) siguen mandando.

## 4. Lo que rompe un reparto ingenuo

Cuatro cosas, todas documentadas y todas capaces de producir un número plausible y equivocado:

1. **Ceuta y Melilla van a otra hora**: punta 11–15 y 19–23; llano 8–11, 15–19 y 23–24; valle 0–8. Un
   reparto peninsular aplicado allí es incorrecto. Ver D-13.
2. **El término de potencia del 2.0TD tiene dos periodos, no tres** (art. 7.4: punta-llano agrupa P1 y
   P2; valle es P3). El reparto de tres periodos es del **término de energía**. Mezclarlos da una
   comparación potencia/consumo sin sentido.
3. **El PVPC no tiene periodos**: es un precio horario único que publica REE. Los periodos viven en
   peajes y cargos. Un informe que multiplique PVPC horario por periodo tarifario está mezclando dos
   cosas distintas.
4. **Autoconsumo**: el peaje 2.0TDA grava la energía autoconsumida con sus propios tres términos
   (art. 6.3.a). No es el mismo consumo que el de red y no se suma sin decirlo.

## 5. Los diez casos de referencia

Viven en `testdata/tariff/`, uno por fichero, con el resultado esperado escrito a mano. **No se editan
para que pase un test** (regla dura de `AGENTS.md`).

| Caso | Fecha | Qué fija | Esperado (punta / llano / valle) |
|---|---|---|---|
| `TAR-01` | mié 2026-11-18 | Laborable plano, 1 kWh/hora | 8.000 / 8.000 / 8.000 |
| `TAR-02` | sáb 2026-11-21 | Sábado | 0 / 0 / 24.000 |
| `TAR-03` | dom 2026-11-22 | Domingo | 0 / 0 / 24.000 |
| `TAR-04` | mar 2026-01-06 | 6 de enero, citado en la norma | 0 / 0 / 24.000 |
| `TAR-05` | lun 2026-10-12 | Festivo nacional con fecha fija en lunes | 0 / 0 / 24.000 |
| `TAR-06` | vie 2026-12-25 | Navidad, festivo nacional | 0 / 0 / 24.000 |
| `TAR-07` | jue 2026-12-24 | Nochebuena **no** es festivo: laborable | 8.000 / 8.000 / 8.000 |
| `TAR-08` | dom 2026-03-29 | Día de 23 horas | 0 / 0 / 23.000 |
| `TAR-09` | dom 2026-10-25 | Día de 25 horas | 0 / 0 / 25.000 |
| `TAR-10` | mié 2026-11-18 | Fronteras 10:00, 14:00, 18:00, 22:00 | 6.000 / 8.000 / 0.000 |
| `TAR-11` | vie 2026-04-03 | Viernes Santo: festivo nacional de fecha móvil, NO valle (D-12) | 8.000 / 8.000 / 8.000 |
| `TAR-12` | lun 2026-12-07 | Festivo trasladado (sustituye al 6 de diciembre, domingo), NO valle (D-12) | 8.000 / 8.000 / 8.000 |
| `TAR-13` | mié 2026-11-18 | Ceuta/Melilla laborable plano: la otra tabla reparte también 8/8/8 (D-13) | 8.000 / 8.000 / 8.000 |
| `TAR-14` | mié 2026-11-18 | Ceuta/Melilla en horas de frontera: distingue la tabla ceutí de la peninsular (D-13) | 7.000 / 8.000 / 1.000 |

El cálculo de `TAR-01` es el que cualquiera puede repetir a mano: punta 10–14 (4 h) + 18–22 (4 h); llano
8–10 (2 h) + 14–18 (4 h) + 22–24 (2 h); valle 0–8 (8 h). Con 1 kWh en cada hora: 8 / 8 / 8.

El de `TAR-10` es el que caza los errores de borde: 10:00 es punta (empieza el tramo), 14:00 es llano
(termina la punta), 18:00 es punta, 21:00 es punta —la banda es 18:00-22:00— y 22:00 es llano.
Punta 2.000 + 3.000 + 1.000 = 6.000; llano 1.000 + 1.000 + 2.000 + 1.000 + 2.000 + 1.000 = 8.000.

**Fe de erratas (2026-11-30).** La primera versión de este caso contaba 21:00 como llano y esperaba
5.000 / 9.000. Era un error de aritmética manual, no de lectura: el art. 7.3 es inequívoco, la
implementación de `internal/tariff` lo calculaba bien y fue ella la que destapó el error. Se corrigió la
expectativa del caso y estas dos frases; **las horas de consumo del caso no se han tocado**, y la regla
de no editar un caso para que pase un test sigue intacta: aquí no se ha cambiado el caso para que pase,
se ha cambiado porque estaba mal, con la fecha y el motivo escritos.

## 6. Decisiones abiertas

- **D-12 · CERRADA el 2026-11-30: lectura literal.** El Viernes Santo y cualquier festivo nacional de
  fecha móvil **no son valle**: la exclusión del artículo 7.3 («los que no tienen fecha fija») se aplica
  tal cual, y esos días son laborables a efectos tarifarios, con reparto normal de punta, llano y valle.
  Consecuencia práctica: solo cuentan los festivos nacionales de **fecha fija** —1 de enero, 6 de enero, 1 de mayo, 15 de
  agosto, 12 de octubre, 1 de noviembre, 6 y 8 de diciembre y 25 de diciembre—, y el 6 de enero lo nombra
  además el artículo por su cuenta.

  **Por qué la tabla fija basta, aunque la norma excluya «los sustituibles».** Un festivo nacional de
  fecha fija solo se puede sustituir cuando cae en domingo (art. 37.2 del Estatuto de los Trabajadores:
  se traslada el descanso, no se trabaja el domingo). Y el domingo ya es valle por la regla general. Es
  decir: en los años en que el 1 de noviembre o el 6 de diciembre son sustituibles caen en domingo y
  valle es lo mismo con tabla o sin ella; en los años en que caen en lunes no son sustituibles y siguen
  siendo festivo, luego valle. **Incluirlos en la tabla fija da el mismo resultado que consultar el
  calendario de cada año**, sin mantener una tabla por año ni fallar en un año sin datos. Se deja escrito
  aquí porque es el punto donde la letra de la norma y el resultado práctico parecen separarse. Los trasladados (como el 7 de diciembre de 2026, que
  sustituye al 6, domingo) tampoco son valle: son «sustituibles» y la exclusión los alcanza igual.
- **D-13 · CERRADA el 2026-11-30: se soportan Ceuta y Melilla.** El suministro gana un campo
  `territory` obligatorio con dos valores, `peninsula-balears-canarias` y `ceuta-melilla`, porque la
  Circular 3/2020 solo define dos tablas. Un reparto con la tabla equivocada es un número plausible y
  falso, así que el territorio no se infiere: se exige. El campo vive en `internal/model` y su esquema,
  y `internal/tariff` lo consume para elegir la tabla.

## 7. Procedencia y verificación

- Las citas y las tablas de este documento salen del texto consolidado del BOE citado en §1 y §2,
  leído el 2026-11-30 por un explorador de solo lectura; el propietario debe revisarlo como criterio de
  aceptación de SPIKE-04.
- Los casos de `testdata/tariff/` están calculados a mano a partir de esa regla, no generados por
  código: ese es su valor. Si un caso y el código discrepan, el que se revisa es el código.
- Ningún test de este spike toca la red ni usa credenciales.
