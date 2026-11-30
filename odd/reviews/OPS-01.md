# Review gate · OPS-01

- **Tarea**: OPS-01 (`odd/tasks/ola-1-nucleo.md`)
- **Rama**: `ib/ops-01-skeleton`
- **Fecha**: 2026-11-30
- **Revisor**: subagente de contexto limpio y solo lectura (`gentle-ai-verify`), sin acceso de escritura
  al repositorio. Los ficheros los escribió un worker distinto; el informe lo redacta el coordinador a
  partir de lo que el revisor observó y ejecutó.
- **Alcance**: `git diff dev` sobre 13 ficheros de andamiaje (Makefile, tres scripts, dos workflows,
  `.goreleaser.yaml`, `install.sh`, `go.mod`, `cmd/iberdrola/main.go`, `odd/reviews/`, `.gitignore`).

## Hallazgos

1. **Importante · contradicción entre el scrub y el escaneo de fixtures** (`scripts/check.sh`,
   `scripts/scrub-fixtures.sh`). El mensaje de fallo mandaba pasar la salida por el scrub, pero el
   scrub sustituía por `12345678X` y `X0000000T`, que siguen teniendo forma de DNI y NIE: el resultado
   scrubbed volvía a fallar el escaneo. El pipeline que manda `AGENTS.md` §2 quedaba en un bucle sin
   salida. **Corregido**: los reemplazos son ahora `SA-CUPS-0001`, `SA-IBAN-0001`, `SA-DNI-0001`,
   `SA-NIE-0001`, `SA-JWT-0001` y `redacted@example.invalid`, y se verificó que la salida del scrub
   pasa el escaneo (`exit=0`).
2. **Importante · el scrub podía no anonimizar nada en macOS.** Los patrones usan `\b`, que es
   GNU-only; BSD sed lo ignora y el DNI/NIE real sobrevivía al scrub, en silencio y siendo el único
   paso de anonimización (P-07). **Corregido**: el script usa `gsed` si existe, acepta un `sed` de
   GNU y **falla con código 2 y un mensaje explícito** en cualquier otro caso. Verificado en esta
   máquina (GNU sed); el comportamiento en BSD está razonado por norma, no ejecutado, y así se
   declara.
3. **Importante · el CI podía quedar verde sin haber corrido los linters.** El job `check` invocaba
   `check.sh` sin `--strict`, así que si `staticcheck` o `govulncheck` no estaban en el `PATH` del
   runner imprimían `SKIP` y el job pasaba. Además el paso de instalación no añadía
   `$(go env GOPATH)/bin` al `PATH`. **Corregido**: `make check STRICT=--strict` en Unix,
   `bash scripts/check.sh --strict` en Windows, y `echo "$(go env GOPATH)/bin" >> "$GITHUB_PATH"`.
4. **Menor · `cmd/iberdrola/main.go` escribe stdout con `fmt.Print*`**, que `AGENTS.md` §5.1 prohíbe
   fuera de `internal/output`. Es un stub anterior a `CORE-01`, y el test que lo impone (ARCH-01) aún
   no existe. **Aceptado como deuda declarada**: comentario en el fichero que nombra a CORE-01 y
   ARCH-01, y anotado en la tarea. No se crea `internal/output` a medias para taparlo, porque su
   superficie es de CORE-01.
5. **Menor · `ci.yml` sin bloque `permissions`.** **Corregido**: `permissions: contents: read`.
6. **Menor · `release.yml` se dispara con cualquier etiqueta `v*`**, no con una etiqueta sobre `main`
   (arranque §12). **No corregido**: comprobar que la etiqueta apunta a un commit de `main` exige
   añadir un paso con `git merge-base --is-ancestor` y un `fetch` extra; con un solo humano y `main`
   protegida el riesgo es bajo. Queda como observación para REL-01, que es donde se publica la
   primera release.
7. **Menor · ficheros temporales de ruta fija `/tmp/ib_*_leaks.txt`** en el escaneo de fixtures: no se
   limpiaban si el fallo saltaba antes del `rm`, no respetaban `TMPDIR` y chocaban entre ejecuciones
   concurrentes. **Corregido**: `mktemp -d` bajo `$TMPDIR` y `trap ... EXIT INT TERM`.
8. **Menor · `odd/reviews/README.md` referenciaba `odd/backlog.md`**, que no existía. **Corregido**:
   creado con el formato de `REF-<n>`.
9. **Observación · falta el «security semanal»** (govulncheck + licencias, nada AGPL) que pide §12.
   No entra en el detalle de OPS-01; se registra para OPS-02.
10. **Observación · `install.sh` habla en español** mientras §6.4 pide inglés para mensajes del
    programa. Es una decisión de UX portada de trafico-cli (el instalador se lee como la CLI); queda
    declarada como excepción consciente, no como descuido.
11. **Observación · `.gitignore` con patrones no anclados** (`*.out`, `*.db`, `coverage/`) podrían
    ignorar en silencio un fixture futuro bajo `testdata/`. Hoy no ignoran nada del árbol (verificado);
    se deja anotado para cuando lleguen los primeros fixtures de fuente.
12. **Nit · el scrub no casa DNI/NIE con letra final minúscula.** Los DNI/NIE reales van en mayúscula;
    riesgo bajo, declarado.

**Defecto encontrado por el coordinador al verificar (no estaba en el informe del revisor):**
`.gitignore` ignoraba `iberdrola` sin anclar, así que **`cmd/iberdrola/main.go` nunca entró en el
commit** y el CI habría fallado al mergear con el módulo sin paquete principal. Corregido anclando
`/iberdrola` y `/iberdrola.exe`, y verificado con `git check-ignore`.

## Evidencia de verificación

Ejecutada por el revisor en contexto limpio y repetida por el coordinador:

- `bash scripts/check.sh` → `==> check: OK (all steps passed)`, `exit=0`; `--strict` también verde.
- `bash -n` sobre los tres scripts de shell y `sh -n` sobre `install.sh` → sin errores.
- `gofmt -l .` vacío; `go build ./...` y `go vet ./...` verdes; staticcheck y govulncheck instalados
  presentes en el `PATH` usado.
- Escaneo de fixtures con fugas plantadas (CUPS, IBAN, DNI, NIE, JWT): las cinco detectadas,
  `FAIL: possible personal data found in testdata/`, `exit=1`. Con la salida del scrub en `testdata/`:
  `exit=0`.
- Review gate, nueve casos: sin ID `0`; ID sin informe `1`; informe completo `0`; sin `## Veredicto`
  `1`; menos de 200 bytes `1`; ID en minúsculas con informe ausente `1`; prefijo pegado (`XOPS-01`)
  sin coincidencia; sin argumentos `2`.
- `install.sh` con funciones stub, sin red: checksum inválido aborta con `exit=1` y «No se ha
  instalado nada» **antes** de desempaquetar; `--help` `0`; argumento desconocido `2`.
- YAML: los dos workflows y `.goreleaser.yaml` parsean.
- Sin secretos en el diff (grep sobre los 13 ficheros).
- No verificado, y se dice: `goreleaser check` (binario ausente), `PATH` real de los runners de macOS
  y Windows, y el comportamiento de BSD sed (razonado, no ejecutado).

## Veredicto

**Aprobado con correcciones, y las correcciones están aplicadas.** Nada bloqueante: no hay fugas, no
hay datos personales en el diff, los scripts ejecutan y fallan cuando deben, y el CI prepara la matriz
de los tres sistemas. Los tres hallazgos importantes (bucle scrub↔escaneo, scrub silencioso en BSD y
CI verde sin linters) están corregidos y verificados en este mismo PR; el resto queda anotado con
dueño (REL-01, OPS-02, CORE-01/ARCH-01).
