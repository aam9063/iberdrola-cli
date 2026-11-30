# Review gate · CORE-01

- **Tarea**: CORE-01 (`odd/tasks/ola-1-nucleo.md`, T2)
- **Rama**: `ib/core-01-output`
- **Fecha**: 2026-11-30
- **Revisor**: subagente de contexto limpio y solo lectura (`gentle-ai-verify`) sobre una copia del
  árbol; el workspace no se modificó (verificado antes y después). El informe lo redacta el
  coordinador a partir de lo observado y ejecutado por el revisor.
- **Alcance**: `internal/output` (escritura de stdout, sobre JSON de §6.1, errores y códigos de §6.3),
  `internal/cli` (primitivas de render y muestras de §5.2), `testdata/render/` (9 fixtures),
  `cmd/iberdrola/main.go` enrutado por `internal/output`, y `go.mod`/`go.sum` con dos dependencias
  (`charmbracelet/x/ansi`, `shopspring/decimal`).

## Hallazgos

1. **Importante · una columna de barras con todos los valores a cero abortaba el render**
   (`internal/cli/bars.go:47`). Un hogar vacío una semana, o un día registrado como `0.000`, producía
   `bar scale maximum must be positive`: el caso más realista de «no he consumido nada» se convertía
   en error. **Corregido**: un máximo de cero con valor cero es el nivel más bajo de la rampa (`▁`/`#`)
   y un valor ausente sigue siendo hueco. Test nuevo: `TestBarColumnOfOnlyZerosRenderable`, que además
   comprueba que un cero real no se confunde con `sin dato`.
2. **Importante · no había detección de terminal** (`internal/cli/palette.go`). Se respetaban
   `NO_COLOR`, `--no-color` y `TERM=dumb`, pero la salida por tubería —un fichero, un pager, un agente
   capturando stdout— llevaba códigos SGR. Lipgloss lo habría dado gratis; al no usarlo, el deber pasa
   a ser explícito. **Corregido**: `PaletteFromEnv` exige que stdout sea un terminal
   (`os.ModeCharDevice`), con una costura (`isTerminal`) para que el test sea determinista y no dependa
   de si la suite se ejecuta en una terminal. `TestPaletteFromEnv` cubre ahora los cuatro casos.
3. **Menor · dos ayudas se tragaban errores de parseo** (`sumRaw` con `continue` y `rawDecimal`
   devolviendo cero). Hoy era inalcanzable como número equivocado, pero eran las dos funciones que
   todos los comandos van a copiar. **Corregido**: `sumRaw` devuelve `(string, error)` y solo omite lo
   que es `missing`; `rawDecimal` devuelve error en vez de cero; `rowTotals` sustituye a los cuatro
   `totalOf/puntaTotal/...` para propagarlo.
4. **Menor · `cmd/iberdrola/main.go` con dos bloques `import`.** **Corregido**: uno solo.
5. **Menor · el test de procedencia comprobaba presencia, no posición** (`golden_test.go`). La regla es
   «siempre la línea final». **Corregido**: el test exige que el aviso de no afiliación sea la última
   línea y que el bloque de procedencia sea el penúltimo.
6. **Observación · «un test por cada cambio de hora»** (arranque §4.2) es de MODEL-01/TAR-01, no de
   CORE-01. El revisor comprobó con sus propias sondas que la conversión a Madrid es correcta en
   2026-03-29 (`+02:00`) y 2026-10-25 (`+01:00`) y que nada de este unit se rompe esos días.
7. **Observación · «sin TTY imprime la ayuda y no dibuja»** (§5.1) no tiene test todavía porque no hay
   TUI; se añade con TUI-01. El revisor confirmó el comportamiento en el binario de todos modos.
8. **Observación · `check.sh --strict` sigue saltando** el test de arquitectura y `docs spec --check`
   porque sus paquetes no existen. Es deuda declarada de OPS-01, no de este unit.

## La desviación declarada, juzgada

El autor escribió los códigos SGR a mano en vez de usar lipgloss, para que los goldens sean estables
byte a byte entre plataformas. El veredicto del revisor, sin ambages: **aceptable**. Los goldens no
dependen del perfil de color del entorno, la paleta son seis funciones triviales, lipgloss sigue en la
pila para la TUI (Ola 7) y la decisión está documentada con su porqué. Su único coste es exactamente
el hallazgo 2, que ya está pagado.

## Evidencia de verificación

Ejecutada por el revisor en copia limpia y repetida por el coordinador en el árbol:

- `bash scripts/check.sh --strict` → `==> check: OK (all steps passed)`, exit 0.
- `go test ./internal/... -count=1` → 22/22 en la review; con las correcciones, `internal/cli` y
  `internal/output` verdes (incluye el test nuevo de la columna de ceros).
- `go test ./internal/cli/ -run Golden -v` → los dos tests de golden pasan.
- Barrido de ancho 40..140 en seis modos: todas las líneas caben, medido con `ansi.StringWidth`. El
  revisor probó además 38, 39, 141 y 200 columnas: sin desbordes.
- Tabla de códigos de §6.3 contra `internal/output/errors.go`: los 16 tipos exactos, sin inventar
  ninguno, `unknown → internal (1)` y `130` para interrupción.
- Sobre JSON de §6.1: `schema_version`, `meta` con `source`/`fetched_at`/`data_through` (nulo cuando no
  se conoce)/`stale`/`not_affiliated: true`, un único valor por ejecución y diagnóstico por stderr.
- Decimales como cadena (P-09), sin `float64`; `grep time.Now` sobre `internal/` y `cmd/` sin
  coincidencias.
- Ceros y ausencias distintas: `0,00 ▁` frente a `-` con hueco y `· sin dato`.
- Fixtures revisados a ojo: los totales cuadran (69,98 = 14,80 + 21,35 + 33,83 y = suma de los días;
  11,86 kWh y pico 1,10 en el de horas). Sin CUPS completo, DNI, IBAN, correo ni token.
- Binario: `--help` → stdout, exit 0; argumento desconocido → ayuda en stdout, nota en stderr, exit 2.
- No verificado: comportamiento con datos reales de Datadis e i-DE (no hay comandos todavía) y el CI
  en la matriz de tres sistemas (solo ejecución local).

## Veredicto

**Aprobado con correcciones, y las correcciones de los cinco hallazgos están aplicadas en este mismo
PR.** Nada bloqueante: los códigos y el contrato son los del arranque, la salida no desborda en ningún
ancho, un cero no se disfraza de dato ausente y los goldens son la referencia que copiarán los
comandos siguientes.
