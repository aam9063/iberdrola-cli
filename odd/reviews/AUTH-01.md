# Review gate · AUTH-01 (parte 1)

- **Tarea**: AUTH-01 (`odd/tasks/ola-1-nucleo.md`, T6) — **parte 1: el paquete**
- **Rama**: `ib/auth-01-keyring`
- **Fecha**: 2026-11-30
- **Revisores**: dos, porque `internal/auth` es riesgo alto (`AGENTS.md` §5.4): el **review gate** de
  contexto limpio (`gentle-ai-verify`) y, además, una **verificación independiente** adversarial
  (`jd-judge-a`), que es el circuito que pide `ARRANQUE.md` §16.
- **Alcance**: `internal/auth` (auth, keyring, errors, redact, doc), `docs/adr/0004-llavero.md` y las
  dependencias del llavero en `go.mod`/`go.sum`. **Sin cobra y sin comandos**: eso es la parte 2.

## Hallazgos

### Del review gate (aprobado con correcciones)

1. **Importante · el secreto se registraba al guardar, no al leer.** En un proceso nuevo (login en una
   ejecución, consumo en la siguiente) el valor cargado del llavero no estaba en el registro, así que un
   mensaje que lo citara habría salido entero. **Corregido**: `Load` y `Status` registran el valor en
   cuanto lo leen. **Test**: `TestLoadRegistersLoadedSecretForRedaction`, con un blob sembrado a mano —
   el escenario exacto de "nada de este proceso pasó por el guardado" — y **control negativo**: con el
   registro desactivado el test falla y muestra el valor filtrado.
2. **Importante · `Redact` era no determinista y dejaba fragmentos.** Iteraba un mapa, y su propio
   comentario prometía que enmascarar el valor largo primero no dejaba solapes. Con dos secretos
   solapados (una cookie que contiene el token de otra fuente) sobrevivía un fragmento del largo en
   parte de las ejecuciones. **Corregido**: orden estable por longitud descendente. **Test**:
   `TestRedactOverlappingRegisteredSecretsIsDeterministicAndComplete`, 200 ejecuciones.
3. **Importante · el camino de blob corrupto no tenía test.** El comportamiento era correcto
   (`internal`, exit 1, sin eco del blob) pero nadie lo fijaba. **Corregido**: `TestLoadWithCorruptBlobIsTypedInternal`.

### De la verificación independiente (verificado con reservas)

4. **Importante · credenciales de 1 a 7 caracteres se guardaban y no se podían enmascarar.** El suelo de
   registro era 8; el de almacenamiento, cero. El paquete conservaba algo que no podía proteger.
   **Corregido**: el suelo es el mismo número para las dos cosas (`minSecretLen = 4`) y por debajo se
   rechaza al guardar con error de uso. **Test**: `TestStoreRejectsACredentialTooShortToRedact`.
5. **Importante · `json.Marshal(Credential)` escribía el secreto en claro**, que es justo lo que harían
   `--json`, un log o una herramienta MCP de la parte 2. **Corregido por diseño**: el tipo público
   implementa `MarshalJSON` y emite `has_secret`; la serialización real vive en un tipo privado
   (`credentialBlob`) que solo usa el llavero. **Test**: `TestCredentialJSONNeverCarriesTheSecret`, que
   además comprueba que no se filtra el titular.
6. **Importante · un blob de otra fuente, o uno válido pero sin secreto, se servía como credencial
   buena.** **Corregido**: `validateLoaded` compara el `source` con la clave y exige un valor utilizable;
   si no, corrupción (`internal`, exit 1) y a volver a entrar. **Tests**: dos casos.
7. **Menor · el titular vacío se aceptaba** en una credencial de contraseña. **Corregido**.
8. **Menor · `// indirect` en dependencias directas del llavero.** **Corregido** con `go mod tidy`.

### Límites declarados, que no se tapan

- Un eco del backend **con transformación** (`%q`, escapado JSON, cambio de caja, truncado) no lo cubre
  la redacción por subcadena. Es defensa en profundidad: hoy ninguna capa imprime la causa cruda.
- **`Unwrap()` expone la causa cruda** aunque `Error()` esté redactado: la parte 2 no debe imprimir la
  cadena de causas, solo `Error()`. Escrito en el ADR 0004.
- El verificador dejó constancia de lo que **no** puede probar aquí: Keychain real de macOS,
  Credential Manager real de Windows y Secret Service real.

## Evidencia de verificación

- `bash scripts/check.sh --strict` → verde (gofmt, build, vet, staticcheck, govulncheck, arch test,
  escaneo de fixtures, toda la suite).
- `go test ./internal/auth -count=1` → verde, con los ocho tests nuevos de esta ronda.
- `CGO_ENABLED=0` compila en el anfitrión, y con `GOOS=linux` y `GOOS=darwin`.
- **Sonda de fugas del coordinador**: ningún verbo (`%v`, `%+v`, `%#v`, `%s`, `%q`), ni
  `Secret.String()`, ni `Redact` (estructural, registrado, desnudo) dejan ver el secreto **ni sus ocho
  primeros caracteres**.
- El verificador ejecutó el binario linux/amd64 en WSL **sin Secret Service y sin D-Bus**: las cinco
  operaciones devuelven `auth_required` (exit 3) en milisegundos, sin cuelgue ni pánico.
- El propio gate de este PR falló a la primera porque **faltaba este informe**; es la prueba de que el
  gate exige el fichero y no se conforma con un resumen en el cuerpo del PR.

## Veredicto

**Aprobado en las dos pasadas, con todas las correcciones aplicadas en el mismo PR.** Sin bloqueantes:
el paquete no escribe nada fuera del llavero, no filtra el valor ni el titular por los caminos que la
parte 2 va a usar, y falla limpio donde no hay llavero.

---

# Review gate · AUTH-01 (parte 2: la capa de comandos)

- **Fecha**: 2026-11-30
- **Revisor**: subagente de contexto limpio y solo lectura (`gentle-ai-verify`), con sondas propias sobre
  un binario compilado en copia.
- **Alcance**: `internal/cli/{runtime,root,auth,prompts,render_auth}.go`, sus tests, 9 goldens de
  `auth status`, `cmd/iberdrola/main.go`, dependencias de cobra y la entrada `auth` del mapa.

## Hallazgos

1. **Bloqueante · el contrato ASCII estaba roto, y los goldens lo fijaban.** `renderAuthTable` convertía
   solo el rótulo de la fuente; las celdas llevaban `sí`, `contraseña`, `sesión` y `—` en UTF-8, así que
   una terminal ISO-8859-1 recibía mojibake, y los cuatro goldens «ascii» **fijaban la violación** de la
   regla dura §5.1. **Corregido**: se convierte cada celda, y los cuatro goldens se regeneraron y se
   revisaron a ojo. Verificado en el binario: con `LC_ALL=C`, **0 bytes no-ASCII**.
2. **Bloqueante · la regla de ancho no cubría los avisos de login y logout.** La nota de credencial
   guardada (64 celdas) y la de borrado (65) se escribían sin envolver, por encima del suelo de 40
   columnas que la propia regla exige. **Corregido**: las dos pasan por `wrap` con el ancho medido, y
   `TestNoticesRespectTheWidth` las barre de 40 a 140.
3. **Importante · el camino `--yes` no tenía ningún test**, siendo el que el propio mensaje de error
   anuncia. **Corregido**: dos tests, `--source` (una baja) y `--all` (tres).
4. **Importante · Ctrl-D en un prompt se tipaba como error interno.** Es cancelación del usuario, no
   una máquina rota. **Corregido**: `io.EOF` → `cancelled` (exit 2), con test.
5. **Importante · un fallo borrando se describía como un fallo guardando** (`op="store"` en `logout`).
   **Corregido**: `op="delete"`.
6. **Menor · nota engañosa tras un `Status` fallido en `logout`**, y cosméticos de documentación.
   Anotados; la nota neutra se aplica cuando se toque ese camino.

## Lo que no se puede verificar sin una terminal real

Todo lo que el revisor dejó declarado y que asumo como pendiente de humo humano: el eco apagado del
prompt, el flujo de teclas `s`/`n`, el código de salida con Ctrl-C (130 frente a 1) y la restauración
del estado del terminal tras una interrupción. Ningún test puede sustituir a un dedo en un teclado.

## Decisiones de diseño que quedan registradas

- **`internal/cli` importa `internal/auth` directamente.** Es honesto: `internal/app` todavía no existe
  porque ningún comando lee datos de fuentes. Cuando nazca `internal/app` (CMD-01), esta arista se
  reevalúa. El test de arquitectura la permite hoy y sigue prohibiendo el llavero fuera de `internal/auth`.
- **`auth` no tiene `--json`.** Los esquemas viven en `schemas/`, que aún no existe; un contrato JSON sin
  esquema rompería la validación y los goldens de §5.2. Llega con MODEL-01/CMD-01, y hasta entonces el
  mapa lo dice y `--json` devuelve `usage`.
- **Ayuda en español con las descripciones de flags de cobra en inglés.** La plantilla es española; los
  tres textos que cobra genera por su cuenta (`completion`, `help`) siguen en inglés. Se decide una vez:
  o se desactiva `completion` o se localiza la descripción de `--help`.

## Veredicto

**Aprobado con correcciones, aplicadas en el mismo PR.** Los dos bloqueantes eran reales y de cara al
usuario: mojibake en una terminal no-UTF-8 y líneas que se salían del ancho en terminales estrechas.

## Defecto que encontró el CI (tercera vez con la misma raíz)

`govulncheck` falló en el job de Ubuntu con **GO-2026-4971** («panic in Dial and LookupPort when handling
NUL byte on Windows in net»), alcanzable desde `internal/auth/keyring.go` → `keyring.Delete` → `net.Dial`.
No lo vio ningún revisor ni mi propio `check.sh`, y la razón es la misma que en CORE-02: **el análisis
depende del sistema objetivo, no del anfitrión**. En Windows el llavero usa Credential Manager y no hay
`net.Dial`; en Linux el backend habla D-Bus y lo hay.

Dos correcciones, y la segunda es la que importa:

1. **`go 1.26.3` en `go.mod`** (antes `1.26.0`): la vulnerabilidad es de la biblioteca estándar y está
   corregida en `net@go1.26.3`. Verificado con `GOOS=linux govulncheck ./...` → 0 vulnerabilidades
   alcanzables.
2. **`scripts/check.sh` analiza también para Linux**: un segundo `govulncheck` con `GOOS=linux`, para que
   el bucle local vea lo que ve el job de Ubuntu. Sin esto, el mismo susto vuelve cada vez que una
   dependencia alcance código de red solo en Linux.

Tercera vez en el día que un verde local esconde un rojo de otro sistema. No es mala suerte: es que los
chequeos se escriben desde el anfitrión, y el anfitrión no es el mundo.
