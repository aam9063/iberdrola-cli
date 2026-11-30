# Ola 1 — Núcleo: esqueleto, contrato de salida y restricciones duras

Documento de la Ola 1 (§14 y §16 de `docs/ARRANQUE.md`). Autorizada por el propietario el 2026-11-30.
La Ola 0 está cerrada salvo las dos condiciones de la puerta legal que solo el propietario puede
cumplir dentro de sus cuentas; ninguna tarea de esta ola toca las fuentes, así que no depende de ellas.

## Specs

- **S1.** Orden de la ola (§16, literal): «1. OPS-01, copiando y adaptando lo que ya funciona en
  trafico-cli. 2. Cuando cierre, en paralelo si las superficies son disjuntas: CORE-01, CORE-02 y
  ARCH-01. 3. Después: AUTH-01 (riesgo alto, verificador independiente) y OPS-02.»
- **S2.** «Ninguna tarea se cierra sin verificar en el binario y adjuntar la evidencia.»
- **S3.** «`make check` en verde y review gate con informe en `odd/reviews/<ID>.md`.»
- **S4.** «Ningún test toca la red ni usa credenciales reales.»
- **S5.** «Git: rama `ib/<id>-<slug>` desde `dev`, Conventional Commits con el ID, rebase, PR contra
  `dev` y merge a `dev` solo con el CI en verde. Nunca `main`.»
- **S6.** «Si la tarea es grande, `odd/tasks/<id>-<slug>.md` antes de escribir código.»
- **S7.** No se crea `CLAUDE.md` (`docs/adr/0001-workflow.md`). `main` es la rama por defecto y todo PR
  se abre con `--base dev` explícito.
- **S8.** Prefijos admitidos por el review gate (§12): `H|SPIKE|OPS|CORE|ARCH|AUTH|SRC|MODEL|TAR|CMD|MCP|TUI|WATCH|STORE|AGENT|EVAL|QA|REL|REF|CHORE`.
- **S9.** `make` no está instalado en la máquina Windows del propietario (AO-2 del ADR 0001): el bucle
  local usa `bash scripts/check.sh`, y el `Makefile` es la interfaz para el CI y para quien lo tenga.

## Tasks

| ID | Specs | Ruta | Estado | Commit |
|---|---|---|---|---|
| OPS-01 | S1, S3, S7, S8, S9 | inline + worker | hecho | `b485565` (rama `ib/ops-01-skeleton`) |
| CORE-01 | S1, S2 | worker + coordinador | hecho | `internal/output`, `internal/cli`, `testdata/render/` (rama `ib/core-01-output`) |
| CORE-02 | S1, S2 | worker + coordinador | hecho | `internal/config`, `docs/adr/0003-config-xdg.md` (rama `ib/core-02-config`) |
| ARCH-01 | S1, S3 | worker + coordinador | hecho | `internal/arch`, `testdata/arch/` (rama `ib/arch-01-restrictions`) |
| OPS-02 | S1, S8 | worker + coordinador | hecho | `docs/feature-map.md`, job `security` semanal (rama `ib/ops-02-map`) |
| AUTH-01 | S1, S2 | worker + review + verificador | **hecho** (dos partes) | `internal/auth`, `docs/adr/0004-llavero.md`, `internal/cli/{root,auth,runtime,prompts,render_auth}.go` |

## Detalle de OPS-01

Copiar y adaptar de trafico-cli (commit `4e5d19d`) lo que ya funciona, sin reinventar:

- `Makefile` con `build`, `test`, `check`, `golden`, `bench`, `live` (este último solo para el humano).
- `scripts/check.sh`: gofmt, build, vet, staticcheck, govulncheck, tests. Los ganchos para lo que
  todavía no existe (test de arquitectura, fixtures sin datos personales, anti-float, `docs/cli-spec`)
  se escriben de forma que **no fallen por ausencia**: se activan cuando el paquete exista, y cada uno
  se enciende en su tarea (ARCH-01, CORE-01).
- `scripts/require_review.sh` con los prefijos de S8, tolerante a que todavía no haya informes.
- `.github/workflows/ci.yml` (matriz Linux/macOS/Windows + job `review-report`) y `release.yml`
  (GoReleaser al etiquetar `v*` en `main`).
- `.goreleaser.yaml`, `install.sh` con verificación de SHA-256.
- `odd/reviews/_template.md` y `odd/reviews/README.md`.
- `go.mod` con el módulo `github.com/aam9063/iberdrola-cli` y `cmd/iberdrola/main.go` mínimo, para que
  `go build` y `go vet` tengan algo que compilar.
- `.gitignore` ampliado (`bin/`, `dist/`, cobertura de tests) sin tocar `.atl/`.

Fuera de OPS-01: cualquier comando real, cualquier render, cualquier acceso a fuentes.

### Resultado de OPS-01 (2026-11-30)

Andamiaje completo en 13 ficheros, portado de trafico-cli y adaptado. Review gate en
`odd/reviews/OPS-01.md`: **aprobado con correcciones, aplicadas en el mismo PR**. Tres hallazgos
importantes corregidos: el scrub devolvía tokens que volvían a fallar el escaneo de fixtures (bucle sin
salida), el scrub dependía de `\b` de GNU sed y podía no anonimizar nada en macOS en silencio, y el CI
podía quedar verde sin linters por no usar `--strict` ni añadir `$(go env GOPATH)/bin` al `PATH`.
Un cuarto defecto lo encontró el coordinador al verificar, no el revisor: `.gitignore` ignoraba
`iberdrola` sin anclar y **`cmd/iberdrola/main.go` no entró en el commit**; habría roto el CI al
mergear.

**Deuda declarada, con dueño:**

- `cmd/iberdrola/main.go` escribe stdout con `fmt.Print*`, que §5.1 prohíbe fuera de `internal/output`.
  Es el stub previo a CORE-01 y lo cierra ARCH-01; no se crea `internal/output` a medias ahora.
- `.github/workflows/release.yml` se dispara con cualquier etiqueta `v*`; la comprobación de que la
  etiqueta cuelga de `main` es de REL-01.
- El «security semanal» de §12 (govulncheck + licencias, nada AGPL) es de OPS-02.
- Patrones de `.gitignore` sin anclar (`*.db`, `coverage/`) revisar cuando lleguen fixtures de fuente.

## Log

- **L1.** Autorización del propietario (2026-11-30), opción elegida: «Ola 1 según §16». Texto de
  referencia en `docs/ARRANQUE.md` §16, cuyo orden y reglas se copian en S1 a S6 sin paráfrasis.
- **L2.** En la misma conversación, el propietario revierte Iberdrola Clientes (riesgo asumido) y eso
  devuelve la Ola 4 a activa. No cambia el orden de esta ola, pero OPS-01 debe dejar el CI preparado
  para la matriz de tres SO que SRC-04 necesitará.

### Resultado de CORE-01 (2026-11-30)

`internal/output` es el único escritor de stdout: sobre JSON de §6.1, sobre de error y los 16 tipos
con sus códigos de §6.3, decimales como cadena. `internal/cli` trae las primitivas genéricas —tabla,
barras con alternativa ASCII, símbolos de estado con texto, ancho adaptable, paleta propia— y las dos
muestras de §5.2 con nueve goldens. `main.go` dejó de usar `fmt.Print*`: la deuda de OPS-01 está
cerrada.

Review en `odd/reviews/CORE-01.md`: **aprobado con correcciones, aplicadas**. Las dos importantes eran
reales y de usuario: una columna de barras con todos los ceros abortaba el render (un hogar vacío una
semana), y la salida por tubería llevaba códigos de color porque nadie miraba si stdout era un
terminal.

**Decisiones que sobreviven, con su porqué:** los códigos SGR se escriben a mano en vez de con
lipgloss, para que los goldens no dependan del perfil de color del entorno; el revisor lo aprobó y su
coste (detección de terminal) ya está pagado. lipgloss sigue reservado para la TUI.

**Deuda con dueño:** el ancho real de la terminal se medirá en la primera tarea de comando (hoy el
ancho es un parámetro); el test de «sin TTY no dibuja» llega con TUI-01; el test de cada cambio de hora
es de MODEL-01/TAR-01.

### Resultado de CORE-02 (2026-11-30)

`internal/config` resuelve dónde vive cada cosa (XDG con alternativas por sistema: `%AppData%` en
Windows, `$HOME/.config` en Unix) y es el único que escribe configuración, con fichero temporal en el
mismo directorio, `fsync`, `0600` y `rename`. `Load` es estricto (`DisallowUnknownFields`), parte de
los valores por defecto (D-03: `datadis`) y clasifica como `usage` (exit 2) todo lo que es entrada del
usuario —TOML malformado, clave desconocida, valor inválido, permisos anchos— y como `internal`
(exit 1) los fallos reales de lectura.

Review en `odd/reviews/CORE-02.md`: **aprobado con correcciones, aplicadas**. Las tres menores eran de
contrato: ruta duplicada en los mensajes de uso, la rama `internal` sin test y `Save` escribiendo
configuraciones que `Load` rechazaría.

**Decisión que ARCH-01 debe congelar:** `internal/config → internal/output` es correcta. `output` no es
el render: es el contrato de errores de §6.3, y su `Error` es el tipo que todos los consumidores
comparten.

**Deuda con dueño:** `fsync` del directorio tras el `rename` (durabilidad ante corte de energía) cuando
algo escriba de verdad; sinks y umbrales NO están modelados porque nadie los consume hasta WATCH-01, y
así está escrito en el ADR 0003.

### Resultado de ARCH-01 (2026-11-30)

La tabla de §5.1 deja de ser una intención: `internal/arch` la convierte en tests que rompen el CI, con
`go/parser` y sin dependencias nuevas. Ocho reglas —HTTP solo en `source`, la puerta de `internal/app`,
TUI sin CLI, pureza de `model`/`tariff`, llavero solo en `auth`, stdout solo desde `output`, anti-float
y la arista permitida `config → output`— y, por cada una, un árbol de fixtures con el ejemplo malo que
prueba que muerde.

Review en `odd/reviews/ARCH-01.md`: **aprobado con correcciones, aplicadas**. Las tres importantes eran
reales: un `import . "os"` esquivaba la regla de stdout por completo, las lecturas del stream
(`os.Stdout.Stat()`) se rechazaban como si fueran escrituras, y la regla de la TUI comparaba el import
exacto, así que un subpaquete de `internal/cli` se colaba.

**Decisión pendiente del propietario:** prohibir `log`/`log/slog` fuera de `internal/output`. Hoy
`log.Println` en cualquier paquete no produce hallazgo (§5.1 no lo nombra). Declarado en el README y en
el informe; no se tapa por iniciativa del revisor.

### Resultado de OPS-02 (2026-11-30)

`docs/feature-map.md` nace con el formato de `AGENTS.md` §3, la tabla de dónde aterrizará cada
funcionalidad (nombres de §5.1, tareas de §14) y la regla dura de mantenerlo en el mismo PR. El CI gana
el **security semanal** que pide §12: `govulncheck` y auditoría de licencias con `go-licenses`, fail
closed, sin credenciales y con `contents: read`.

Review en `odd/reviews/OPS-02.md`: **rechazado en la primera pasada**. El bloqueante era mío y de una
línea: una edición se comió el salto entre el comentario del gate y la clave `review-report:`, así que
el job del review gate desapareció del workflow y sus propiedades se pegaran a `check`. Efecto real: el
CI habría quedado verde en `push` sin compilar nada y la regla dura de §5.1 se habría quedado sin
dientes. Corregido y verificado contando jobs, no listándolos. También se cerraron: el escaneo de
licencias en fail-open, `doctor`/`version` mal asignados en el mapa, WATCH-02 ausente y el comentario
del cron confundiendo UTC con hora local.

### Resultado de AUTH-01 parte 1 (2026-11-30)

`internal/auth` con el llavero detrás de una interfaz (backend falso en tests, adapter `zalando/go-keyring`
elegido y justificado: el de `99designs` exige cgo en macOS y rompe `CGO_ENABLED=0`), sesión por fuente,
`Status` que nunca devuelve el valor ni un prefijo, y redacción de secretos. Compila cruzado con
`CGO_ENABLED=0` en linux/darwin/windows.

**Doble circuito por ser riesgo alto:** review gate de contexto limpio (aprobado con correcciones:
registro al leer, redacción no determinista con secretos solapados, camino de blob corrupto sin test) y
**verificación independiente** (verificado con reservas), que encontró cuatro huecos más: credenciales de
1 a 7 caracteres se guardaban sin poder enmascararse, `json.Marshal(Credential)` llevaba el secreto, un
blob de otra fuente se servía como válido, y el titular vacío se aceptaba. Los cuatro cerrados.

**Parte 2 pendiente:** el árbol de comandos `auth login/status/logout` con cobra, que es lo que consume
esta API.

### Resultado de AUTH-01 parte 2 (2026-11-30)

Cierra la Ola 1: cobra, `iberdrola auth login|status|logout` sobre `internal/auth`, goldens del estado a
100, 60 y 50 columnas, y la entrada `auth` en el mapa. Tres reglas que la capa de comandos impone y que
verifiqué en el binario real: **la contraseña no acepta flag** (`--password` no existe), **no se lee de
una tubería** (`echo x | iberdrola auth login` → `usage`, exit 2), y **`logout` sin TTY exige `--yes`**
(`confirmation_required`, exit 2).

Review en `odd/reviews/AUTH-01.md` (sección de la parte 2): **dos bloqueantes** —el contrato ASCII roto,
con los goldens «ascii» fijando la violación, y las notas de login/logout sin envolver, que se salían del
ancho entre 40 y 63 columnas— corregidos y verificados (`LC_ALL=C` → 0 bytes no-ASCII en el binario).

### Adenda: la regla de `log` (2026-11-30)

El propietario decidió cerrar el límite que declaró ARCH-01: `log` y `log/slog` quedan prohibidos fuera de
`internal/output` (regla `diagnostics-only-output`), con fixture doble y control negativo sobre el árbol
real. Y decidió también **diferir H-05 (el banner) a la Ola 7**, donde se diseña junto al marco que lo
integra y se revisa en la grabación VHS.
