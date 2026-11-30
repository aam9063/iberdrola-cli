# testdata/arch/ — ejemplos malos de ARCH-01

Cada fila de restricciones duras de `AGENTS.md` §5.1 y de `docs/ARRANQUE.md` §8.2
tiene aquí un árbol sintético mínimo que el revisor de arquitectura
(`internal/arch`) rechaza, y un test que afirma el mensaje exacto de rechazo.
Criterio de aceptación: «cada regla tiene un test que falla con un ejemplo malo».

## Estructura

Un directorio por regla. Dentro, un árbol que imita la forma del repositorio
(`internal/app/...`, `cmd/...`), con:

- un fichero que viola la regla y (cuando aporta) un fichero legítimo en la
  localización permitida, para demostrar en el mismo escaneo que el revisor no
  da falsos positivos;
- nombre del directorio = identificador de regla que devuelve `internal/arch`.

| Directorio | Regla | Qué simula |
|---|---|---|
| `http-outside-source` | `http-only-source` | `internal/app` importa `net/http`; `internal/source/ide` con la misma importación queda limpio en el mismo escaneo |
| `presentation-app-door` | `presentation-app-door` | `internal/cli` importa `internal/source`; el Paso por `internal/app` queda limpio |
| `log-outside-output` | (Regla nueva) | `internal/cli` importando `log` y `log/slog`; `internal/output` usándolo: limpio |
| `tui-not-cli` | `tui-not-cli` | `internal/tui` importa `internal/cli` |
| `pure-model-tariff` | `pure-model-tariff` | `internal/tariff` importa `os` y llama `time.Now`; un reloj tras alias (`tw "time"`) también cae; el modelo que recibe horas se queda limpio |
| `keyring-only-auth` | `keyring-only-auth` | `internal/cli` importa `github.com/zalando/go-keyring`; `internal/auth` con la misma importación queda limpio |
| `stdout-only-output` | `stdout-only-output` | `internal/cli` escribe en un stream por `fmt.Println`, por el builtin `println`, con `os.Stdout.Write` y entregando `os.Stderr` a `fmt.Fprint` |
| `stdout-read-in-cli` | (Excepción de lectura) | `internal/cli` pasa `os.Stdout` a una función local de solo lectura, como `palette.go` detecta terminal: limpio |
| `stdout-cmd-through-output` | (Excepción de `cmd/`) | `cmd/main.go` legítimo: streams como argumento de `output.*` y `os.Exit(2)`: limpio |
| `anti-float` | `anti-float` | `internal/cli` usa `float64`, `float32` y `strconv.ParseFloat`; el modelo decimal exacto queda limpio |

## Por qué estos ficheros no compilan como parte del módulo

Los ficheros llevan la línea `//go:build ignore` Y viven bajo `testdata/`,
por las dos razones por separado:

1. La herramienta Go ignora por completo los directorios llamados `testdata`
   (no los considera paquetes), así que `go build ./...`, `go vet ./...` y
   `go test ./...` jamás los compilan.
2. El build tag `ignore` añade un segundo candado: si un fichero se copia
   fuera de `testdata/`, sigue excluido de cualquier build normal.

Además, `internal/arch.Scan` salta los directorios `testdata`, de modo que el
escaneo Estricto del árbol real no ve los ejemplos malos: los tests los
escanean directamente con `ScanTree`, pasando el directorio del árbol
sintético y el path real del módulo.

Los ficheros están formateados con gofmt de todas formas, porque
`scripts/check.sh` ejecuta `gofmt -l .` sobre todo el repositorio.

## Datos personales

Ningún fichero contiene CUPS, DNI/NIE, IBAN ni JWT: los identificadores son
inventados y neutros (consumo sintético tipo «1.234 kWh»), porque
`scripts/check.sh` escanea `testdata/` con patrones de datos personales.

## Decisiones documentadas (recogidas del encargo de ARCH-01)

- **`os.Exit` no es una escritura en un stream**: es terminación de proceso;
  la regla la permite y el uso legítimo está en `cmd/`, donde el stub de OPS-01
  ya la usa para el código de salida.
- **La excepción `cmd/` es más estrecha de lo que parece, y más ancha en un
  punto**: `cmd/` no imprime (`fmt.Print*` tampoco allí), pero sí puede pasar
  `os.Stdout` a una función **local del propio paquete** —eso queda como uso
  local y se acepta, igual que en `internal/cli`—. Lo que no puede es entregar
  el stream a **otro paquete** ni escribir en él. En la práctica: `cmd/`
  entrega los streams a `output` y sale con `os.Exit`.
- **Leer el stdout (terminal, color) no es escribirlo**: pasar el stream a una
  función local del mismo paquete se acepta; la función local es parte del
  mismo escaneo.
- **Lecturas del stream**: `Stat`, `Fd` y `Name` sobre `os.Stdout`/`os.Stderr`
  se aceptan en cualquier paquete. Preguntar si stdout es un terminal es una
  lectura, no una escritura, y rechazarla empujaría a desactivar la regla
  (`internal/cli/palette.go` la necesita). El fixture `stdout-read-in-cli`
  cubre las dos formas: pasar el stream a una función local y llamar al método
  directamente.
- **Anti-float autoritativo**: el check de `scripts/check.sh` para
  model/tariff queda como cinturón redundante; este test es el muro, y cubre
  también el camino de render (`internal/cli`), que el grep no veía.

## Límites del revisor (lo que un escaneo sintáctico no ve)

- `crypto/tls` y `net` (sockets en crudo): la regla 1 sigue la importación de
  `net/http`, puerta de entrada de todo cliente HTTP de este stack.
- `dot imports` de `os`/`time`/`fmt`/`strconv`: se marcan **en el import**, que
  es donde se pueden marcar; lo que se pierde es la visibilidad de cada uso
  posterior. Un `import . "os"` en model o tariff produce dos hallazgos (pureza
  y streams), porque ciega las dos reglas.
- Enlaces indirectos de flujo (`w := os.Stdout` está prohibido, pero el uso
  posterior de `w` necesita análisis de flujo; una función local que reciba el
  stream por parámetro y escriba en él tampoco es visible: las cubre el review
  gate, no este test).
- ~~`log` de la biblioteca estándar~~: desde el 2026-11-30 **sí hay regla**
  (`diagnostics-only-output`): prohibido fuera de `internal/output`. Dejó de ser
  un punto ciego por decisión del propietario.
- Depuradores de dependencia de terceros que escriban en os.Stdout por su
  cuenta: fuera del alcance de un scan sintáctico del repositorio.
