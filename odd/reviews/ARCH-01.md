# Review gate · ARCH-01

- **Tarea**: ARCH-01 (`odd/tasks/ola-1-nucleo.md`, T4)
- **Rama**: `ib/arch-01-restrictions`
- **Fecha**: 2026-11-30
- **Revisor**: subagente de contexto limpio y solo lectura (`gentle-ai-verify`), con sondas propias en
  una copia del repositorio; el workspace quedó intacto (verificado antes y después).
- **Alcance**: `internal/arch/` (checker, reglas, walker y 12 tests) y `testdata/arch/` (9 árboles de
  fixtures, 22 ficheros `.go` con `//go:build ignore`).

## Hallazgos

1. **Importante · un `import . "os"` esquivaba la regla de stdout.** El checker marcaba el dot import
   de `os` solo dentro de los paquetes puros (`model`, `tariff`), así que `internal/cli` con
   `import . "os"` y `Stdout.Write(...)` producía **cero hallazgos**: justo la puerta que la regla
   vigila. **Corregido**: el dot import de `os` se marca también fuera de `internal/output` (igual
   que ya se hacía con `fmt`), y dentro de los paquetes puros produce dos hallazgos, porque ciega dos
   reglas. Fixture nuevo: `stdout-only-output/internal/cli/dot_os.go`.
2. **Importante · el README sobreafirmaba dos cosas.** Decía que los dot imports de `os` se marcan
   (falso hasta la corrección 1) y describía la excepción de `cmd/` como «solo entrega los streams a
   `internal/output`», cuando la excepción real es más ancha en un punto (pasar el stream a una
   función **local** del paquete se acepta) y más estrecha en otro (`fmt.Print*` tampoco allí).
   **Corregido**: las dos afirmaciones reescritas y la vieja contradictoria eliminada.
3. **Importante · falso positivo con lecturas directas del stream.** `os.Stdout.Stat()` —y `Fd()`,
   `Name()`— en `internal/cli` se rechazaba con «kept outside internal/output». Hoy no salta porque
   `palette.go` envuelve la llamada en una función local, pero una API de consola que use `.Fd()`
   habría hecho sonar la alarma y, con ella, la tentación de desactivar el test. **Corregido**: las
   llamadas a métodos que no escriben se aceptan como lectura; los métodos que escriben siguen
   prohibidos. Fixture nuevo: `stdout-read-in-cli/internal/cli/detect_method.go` (limpio).
4. **Menor · el paquete `log` escapa.** `log.Println` en `internal/cli` no produce hallazgo: escribe
   en stderr por defecto y §5.1 no lo nombra. **No corregido**: prohibir `log`/`log/slog` fuera de
   `internal/output` es una decisión de diseño que debe tomar el propietario, no un agujero que tape
   el revisor. Queda declarado en el README como límite conocido.
5. **Menor · `tui-not-cli` comparaba el import exacto**, así que `internal/tui` importando
   `internal/cli/sub` se colaba. **Corregido**: la regla compara por prefijo de ruta, como ya hacía la
   de `source`. Fixture nuevo: `tui-not-cli/internal/tui/nested.go`.
6. **Menor · el escaneo de fixtures sin datos personales no tiene ejemplo negativo.** Su prueba vive
   en `scripts/check.sh`, no en `internal/arch`, y meter un ejemplo con un CUPS dentro de `testdata/`
   haría que el propio escaneo se pusiera en rojo: no se puede autoprobar dentro del árbol que
   vigila. Se deja documentado como limitación del diseño, con el control manual hecho en el PR de
   OPS-01 (fuga plantada, capturada, `exit=1`).

## Tabla del revisor: violación inyectada → ¿capturada?

| Violación (inyectada por el revisor, no fixtures del autor) | ¿Capturada? |
|---|---|
| `net/http` en `internal/cli`, también con alias | sí |
| `internal/cli` y `internal/mcp` → `internal/source` | sí |
| `internal/tui` → `internal/cli` | sí |
| `os` y `time.Now` en `internal/tariff` y `internal/model` | sí |
| clave del llavero fuera de `internal/auth` | sí |
| `float64`, `float32`, `ParseFloat` en `cli` y `model` | sí |
| `fmt.Print*`, `print`, `println`, `os.Stdout.Write` | sí |
| `log.SetOutput(os.Stdout)` | sí |
| `log.Println` | no (declarado) |
| `os.Stdout` pasado a una función que escribe en su cuerpo | no (declarado: necesita flujo) |
| `import . "os"` + `Stdout.Write` | **no antes, sí ahora** (hallazgo 1) |
| `os.Stdout.Stat()` | **falso positivo antes, aceptado ahora** (hallazgo 3) |
| `internal/tui` → `internal/cli/sub` | **no antes, sí ahora** (hallazgo 5) |

Control negativo: deshabilitando una regla dentro del checker, el test correspondiente falla por
conteo y por mensaje (`3 vs 4`, `1 vs 3`), no por accidente.

## Evidencia de verificación

Ejecutada por el revisor y repetida por el coordinador:

- `bash scripts/check.sh --strict` → verde; `go test ./internal/arch -count=1 -v` → 12/12.
- Control propio del coordinador sobre el árbol **real** (no fixtures): inyectar `net/http` en
  `internal/cli` rompe `TestRealTreeClean` con mensaje y línea exactos; inyectar `import . "os"` en
  `internal/cli` rompe con «dot import "os" blinds the stdout rule»; inyectar una escritura en
  `internal/config` rompe con «os.Stdout written directly»; y un `os.Stdout.Stat()` en `internal/cli`
  **no** rompe nada. Todo revertido después; el árbol queda limpio.
- `gofmt -l .` vacío con los fixtures incluidos; los fixtures no compilan como parte del módulo
  (`//go:build ignore` + estar bajo `testdata/`), verificado con `go build ./...` y `go vet ./...`.
- Los fixtures no contienen datos personales (escaneo del CI verde, y revisados a ojo).
- No verificado: nada pendiente; los límites del escaneo sintáctico están en el README y en el
  hallazgo 4.

## Veredicto

**Aprobado con correcciones, y las correcciones 1, 2, 3 y 5 están aplicadas en este PR.** La 4 se deja
como decisión del propietario y la 6 como limitación documentada. Sin bloqueantes.

Lo que este PR compra, en una línea: la tabla de §5.1 deja de ser una intención y pasa a ser algo que
rompe el CI, con la prueba de que muerde en cada regla.

---

## Adenda (2026-11-30, tras la decisión del propietario sobre `log`)

La revisión original declaró un límite conocido: `log.Println` no producía hallazgo porque §5.1 no nombraba
el paquete. El propietario decidió cerrarlo: **`log` y `log/slog` prohibidos fuera de `internal/output`**.
Regla nueva, `diagnostics-only-output`, con fixture doble (`internal/cli` con los dos imports, y
`internal/output` usándolo como caso legítimo).

**Verificación, que es la que este cambio puede tener:**

- `TestRuleDiagnosticsOnlyOutput` fija los dos hallazgos con su mensaje exacto, y el fixture limpio
  (`internal/output`) demuestra que la regla es sobre la frontera y no sobre el paquete.
- **Control negativo sobre el árbol real**: un `import "log"` en `internal/cli` rompe `TestRealTreeClean`
  con `cannot import "log": diagnostics go through internal/output`. Retirado, verde.
- `bash scripts/check.sh --strict` verde.

**Sin revisor de contexto limpio, y el motivo escrito**: es una regla aditiva de 40 líneas cuya política
acaba de fijar el propietario, sin decisiones de diseño propias, y su prueba son los controles negativos
de arriba más el propio CI. Gastar un turno de revisor aquí sería ceremonia; el criterio se aplicó donde
había sustancia (los tres bloqueantes de la parte 1 y los dos de la parte 2).
