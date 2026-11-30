# Review gate · TAR-01

- **Tarea**: TAR-01 (`internal/tariff`), `docs/ARRANQUE.md` §4.6 y `docs/tarifas.md`
- **Rama**: `ib/tar-01-split`
- **Fecha**: 2026-11-30
- **Revisor**: subagente de contexto limpio y solo lectura (`gentle-ai-verify`), que rederivó las dos
  tablas desde el **texto citado** del art. 7.3, no desde el código, y ejecutó su propia sonda de los
  días de cambio de hora con `TZDIR` roto. `internal/tariff` es riesgo alto (§5.4), así que esto va
  además de la verificación del coordinador.
- **Alcance**: `internal/tariff` (tariff.go, holidays.go, madrid.go y tests), cuatro fixtures nuevas
  (`tar-11`…`tar-14`), la corrección de `tar-10`, `docs/tarifas.md`, `docs/adr/0006-tarifa-periodos.md`.

## Hallazgos

1. **Importante · decisional · la palabra «sustituibles» del art. 7.3 no estaba resuelta por escrito.**
   El 1 de noviembre y el 6 de diciembre son festivos nacionales de fecha fija **y** sustituibles. El
   código los trata como valle siempre. **Cerrado con el propietario y documentado** (ver «La decisión
   que se consultó» abajo): la sustitución solo puede recaer en un festivo que cae en domingo, y el
   domingo ya es valle, así que la tabla fija y la consulta del calendario anual dan el mismo resultado.
   Queda escrito en D-12 para que la próxima persona no tenga que redescubrirlo.
2. **Menor · el comentario de `madrid.go` sobreafirmaba** que la base embebida hace que la zona «resuelva
   idénticamente en toda plataforma». `time/tzdata` es un **respaldo**: Go prefiere el zoneinfo del
   anfitrión si existe. **Corregido**: el comentario dice ahora qué es respaldo y qué no, y por qué el
   resultado es el mismo igualmente.
3. **Menor · los errores del paquete no son tipados** (sin centinelas ni `errors.Is`). Sugerencia del
   revisor para CMD-01. **No aplicado hoy**: no lo exige ninguna regla escrita, y añadir tres centinelas
   sin consumidor es superficie inventada. Anotado para cuando el primer llamador necesite distinguirlos.
4. **Observación · la lista de D-12 repetía el 6 de enero.** **Corregido**.

## La decisión que se consultó (y por qué la tabla fija se queda)

El revisor levantó la duda correcta: la norma excluye los festivos «sustituibles», así que un lector
estricto querría una tabla por año. Se le preguntó al propietario, que eligió esa lectura. Al ir a
implementarla apareció el hecho que lo resuelve: **la sustitución de un festivo nacional de fecha fija
solo se puede ejercer cuando cae en domingo** (se traslada el descanso, no el trabajo del domingo), y el
domingo ya es valle por la regla general. Por tanto:

- año en que el 6 de diciembre cae en domingo → es sustituible, y ese día es valle de todos modos;
- año en que cae en lunes → no es sustituible, sigue siendo festivo, y es valle.

La tabla fija de nueve fechas da **el mismo resultado que consultar el calendario de cada año**, sin
mantener una tabla anual ni fallar en un año sin datos. Se documentó en D-12 en esos términos y se dejó
anotado al propietario por si prefiere la maquinaria anual de todos modos.

## La fe de erratas de TAR-10

El caso TAR-10 lo escribí yo, y estaba mal: puse 21:00 en llano cuando la banda de punta del art. 7.3 es
18:00–22:00. La expectativa corregida es **punta 6.000 (3 h) / llano 8.000 (6 h)**, con las horas de
consumo intactas. Autorizado por el propietario el 2026-11-30 y escrito como lo que es —un error de
aritmética manual, no un cambio de regla— en el propio caso, en `docs/tarifas.md` §5 y aquí. La regla de
no editar un caso para que pase un test sigue intacta: aquí no se cambió el caso para que pasara, se
cambió porque estaba mal y lo destapó la implementación.

## Evidencia de verificación

- `bash scripts/check.sh --strict` → verde (gofmt, build, vet, staticcheck, govulncheck ×2, arquitectura,
  fixtures, anti-float sobre `internal/tariff`, suite completa).
- `go test ./internal/tariff -count=1 -v` → 13 funciones y los subtests de los **14 casos de referencia**,
  ambos territorios hora a hora, D-12 en 2026 y 2027, rechazos y equivalencia de zona. Verde.
- El revisor rederivó las dos tablas desde la cita del art. 7.3 y coincidió hora a hora; verificó a mano
  TAR-01, TAR-02, TAR-05 y la aritmética nueva de TAR-10 y TAR-14 (7/8/1 con su contrafactual 8/7/1).
- Sonda del revisor con `TZDIR` roto: los dos días de cambio de hora dan 23 y 25 horas y los 14 casos
  siguen en verde, así que el resultado no depende del zoneinfo del anfitrión.
- Sonda del coordinador: Viernes Santo y 7 de diciembre son laborables (punta), el 25 de diciembre, el 1
  de noviembre y el 6 de diciembre son valle, 21:00 es punta, 14:00 es llano, y 10:00/18:00 discriminan
  las dos tablas (península punta, Ceuta llano). Una hora no exacta devuelve error, no un periodo vacío.
- Pureza: sin `time.Now`, `os` ni `net/http` fuera de tests; el test de arquitectura lo impone.

## Veredicto

**Aprobado.** Sin bloqueantes. Los tres hallazgos menores quedaron en un comentario corregido, una lista
sin repetición y una sugerencia anotada para el primer llamador. El punto decisional se cerró con el
propietario y con el hecho que lo resuelve, escrito donde se lee.
