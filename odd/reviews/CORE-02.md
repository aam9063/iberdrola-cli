# Review gate · CORE-02

- **Tarea**: CORE-02 (`odd/tasks/ola-1-nucleo.md`, T3)
- **Rama**: `ib/core-02-config`
- **Fecha**: 2026-11-30
- **Revisor**: subagente de contexto limpio y solo lectura (`gentle-ai-verify`), sobre el árbol y con
  sondas propias en copia temporal; el workspace quedó intacto (verificado antes y después).
- **Alcance**: `internal/config` (paths, carga, validación y escritura atómica), `docs/adr/0003-config-xdg.md`
  y la línea de `go-toml/v2` en `go.mod`/`go.sum`.

## Hallazgos

1. **Menor · la ruta aparecía dos veces en los errores de uso** (`internal/config/load.go`). `usage()`
   ya antepone `config: <ruta>: `, y los mensajes internos volvían a incluir prefijo y ruta: se leía
   `config: C:\…\c.toml: config: C:\…\c.toml is invalid: source "zz"…`. **Corregido**: los mensajes
   internos dicen qué pasa, no dónde; el `run: chmod 600 <ruta>` de la condición de permisos se queda,
   porque ahí la ruta es parte de un comando que el usuario va a copiar. Test nuevo:
   `TestUsageMessagesDoNotRepeatThePath`.
2. **Menor · la rama `internal` del contrato de errores no tenía test.** La mitad `usage` (exit 2)
   estaba cubierta con tres casos; la mitad `internal` (exit 1) no tenía ninguno, y es la que decide
   que un fallo de lectura no se disfrace de error de usuario. **Corregido**:
   `TestLoadUnreadablePathIsInternal`, con una ruta que no se puede `stat` en ninguna plataforma
   (`\x00`) y comprobando el código de salida real.
3. **Menor · `Save` escribía configuraciones sin validar.** Se podía guardar `source = "zz"`, que
   `Load` rechaza en la siguiente ejecución: la herramienta no arranca y el mensaje no señala al
   escritor. **Corregido**: `Save` valida antes de escribir, devuelve `usage` y no deja fichero.
   Test nuevo: `TestSaveRefusesAnInvalidConfig`, que además comprueba que no se crea nada.

## Observaciones aceptadas sin cambio

- **`fsync` del fichero pero no del directorio** tras el `rename`. La atomicidad frente a procesos
  concurrentes es correcta (el `rename` es atómico); lo que no está garantizado es la durabilidad ante
  un corte de energía justo después. Se deja anotado para cuando haya algo que merezca esa garantía;
  el coste hoy es cero porque el binario aún no escribe configuración.
- **macOS usa `$HOME/.config`**, no `~/Library/Application Support`, salvo que el usuario fije `XDG_*`.
  Es lo que dice §7 y lo que deja escrito el ADR 0003: decisión documentada, no defecto.
- **Los seis tests de bits POSIX se saltan en Windows, con motivo citado.** Se ejecutan en los jobs de
  Ubuntu y macOS del CI, que es donde pueden probar algo.

## Juicios que se pidieron explícitamente

- **El reparto de rutas es correcto en ejecución, no solo en test.** `ResolvePaths` pasa
  `runtime.GOOS`; la inyección de `goos` es la puerta de las pruebas. Sonda real en Windows:
  `%AppData%\iberdrola-cli\{config.toml,session,iberdrola.db}` y caché en `%LocalAppData%`, y un valor
  estilo XDG en Windows se ignora como debe, igual que un valor relativo.
- **Rechazar un config legible por grupo o mundo es lo correcto**, no una severidad gratuita: §7 fija
  `0600` porque ese fichero guarda alias y localizaciones de suministros, y el error trae el remedio
  ejecutable. El propio `Save` escribe a `0600`, así que quien use la herramienta nunca llega a 0644.
- **`internal/config → internal/output` es la dirección correcta y ARCH-01 debe congelarla así.**
  `output` no es la capa de render: su papel en §8.2 incluye «errores, códigos», y su `Error` **es** el
  contrato de §6.3. Si `config` devolviera errores planos, cada consumidor (CLI, MCP, TUI) repetiría la
  clasificación y podrían divergir.

## Evidencia de verificación

Ejecutada por el revisor y repetida por el coordinador:

- `bash scripts/check.sh --strict` → `==> check: OK (all steps passed)`.
- `go test ./internal/config -count=1 -v` → 15 tests y 5 subtests en verde, 6 SKIP por bits POSIX en
  Windows (con el motivo citado del ADR). Con las correcciones: los tres tests nuevos pasan.
- Sondas en copia temporal: resolución real de rutas en Windows/Unix, clasificación `usage` frente a
  `internal`, y que ningún mensaje de error lleva contenido del fichero (una línea con un valor
  secreto produce un error de TOML sin el valor).
- Sin HTTP en el paquete (`grep net/http` vacío); sin `time.Now`; sin credenciales por ningún lado.
- La línea de `go-toml/v2` en `go.mod` no es una violación: el paquete está listado en §8.1 del
  arranque y el spec manda usarlo.
- No verificable en esta máquina: los seis tests de permisos y de fallo a mitad de escritura, que
  necesitan un núcleo POSIX. Los ejecuta el CI en Linux y macOS.

## Veredicto

**Aprobado con correcciones, y las tres están aplicadas en este PR.** Sin bloqueantes y sin
importantes: el reparto de rutas es correcto en producción, la escritura es atómica y no deja restos,
el contrato de errores está bien clasificado y el paquete no toca credenciales ni escribe stdout.

## Defecto que encontró el CI, no el revisor

La revisión dio por correcto el reparto de rutas «en ejecución y no solo en test». El CI de macOS lo
desmintió en la primera pasada: `joinFor` usaba `filepath.Join` para el caso `windows`, así que en un
anfitrión Unix la ruta Windows salía con separadores mezclados
(`C:\Users\u\AppData\Roaming/iberdrola-cli/config.toml`), y `isBaseDir` preguntaba a `filepath.IsAbs`,
que juzga con las reglas del anfitrión. La ejecución local en Windows no lo vio porque anfitrión y
objetivo coincidían: los dos acertaban por accidente.

Corregido en el mismo PR (segundo commit): `joinFor` une con la regla del sistema **objetivo** y
`isWindowsAbsolute` juzga la ruta Windows sin consultar al anfitrión. Añadidos dos tests que fallan en
cualquier máquina —`TestJoinForFollowsTheTargetSystem` y `TestIsWindowsAbsoluteNeverAsksTheHost`— para
que este defecto no dependa de que el CI corra en tres sistemas.

Lección para el procedimiento: un test parametrizado por sistema operativo solo vale si sus
aserciones son independientes del anfitrión; si el código pregunta al anfitrión, el test hereda el
error y da verde.
