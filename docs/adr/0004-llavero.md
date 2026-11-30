# ADR 0004 — Llavero del sistema, sesión y redacción de secretos

- **Estado**: aceptado
- **Fecha**: 2026-11-30
- **Tarea**: AUTH-01 (partida 1: el paquete `internal/auth`; la capa de comandos es la parte 2)
- **Relaciona con**: `docs/ARRANQUE.md` §7 (almacenamiento), §8.1 (D-04), §8.2 (capas), §9
  (redacción), P-06 y P-07; ADR 0003 (rutas XDG, donde ya se reservó `SessionPath`)

## Contexto

AUTH-01 (riesgo alto) pide donde viven las credenciales de las tres fuentes (`datadis`, `ide`,
`clientes`), con la restricción D-04: una biblioteca **pure Go** que compile con `CGO_ENABLED=0`
en Linux, macOS y Windows. La restricción real no es el deseo estético sino un hecho del entorno:
en un runner de CI de Linux no hay llavero (ni Secret Service ni sesión de D-Bus), y ningún test
puede colgarse, entrar en pánico ni tocar un llavero real por ello (§9).

## Decisión

### Biblioteca elegida: `github.com/zalando/go-keyring` v0.2.8

| Candidata | Veredicto | Motivo |
|---|---|---|
| **zalando/go-keyring** | **elegida** | Pure Go en los tres sistemas: macOS usa `/usr/bin/security` (exec, sin cgo), Windows usa `wincred` + syscall (sin cgo), Linux usa Secret Service vía `godbus/dbus/v5` (pure Go). Licencia MIT. API mínima `Set/Get/Delete` con `ErrNotFound` y `ErrUnsupportedPlatform`, y un simulador (`MockInit`) aparte, que no hace falta: el paquete define su propia abstracción. |
| 99designs/keyring | descartada | Su backend de macOS Keychain (keybase/go-keychain) exige **cgo**, así que `CGO_ENABLED=0` en macOS no puede usar el llavero del sistema: rompe la restricción dura. Además trae backends (`pass`, `file`, `keyctl`) que aquí son superficie más que necesidad. |
| Llavero de ficheros hecho a mano | descartada como base | Un fichero con secretos es una superficie de seguridad propia (permisos, rotación, borrado) que solo se justifica si no hay biblioteca. Como fallback de emergencia está ya documentado y reservado (abajo). |

La biblioteca entra **solo** a través de `internal/auth` (P-06); `internal/arch` rehúye cualquier
otro importe de llavero (test de ARCH-01). El árbol transitivo quedó en `godbus/dbus/v5`,
`danieljoos/wincred` y `golang.org/x/sys`, todas pure Go.

### Realidad de Linux sin llavero

`zalando/go-keyring` en Linux necesita una sesión de D-Bus con Secret Service. En un runner de CI
no la hay, así que la respuesta es **un error limpio, nunca un pánico ni un cuelgue**: el
adaptador traduce el fallo del backend a un error tipado `auth_required` (código 3 de §6.3) con el
mensaje «the system keyring is not available…» y remite a `doctor`. Se comprueba con test: cada
operación exportada (almacenar, cargar, estado, logout) contra un backend que se cae devuelve un
error tipado, sin secretos y sin bloquearse. `ErrUnsupportedPlatform` va por el mismo camino.

`ErrNotFound` es un caso distinto: no es fallo, es **ausencia**. `Status` devuelve un estado
vacío sin error y `Load` devuelve el centinela `ErrNoCredential` envuelto en `auth_required`
(«no credentials stored; run iberdrola login …»). `Logout` sobre una entrada inexistente es una
no-op, porque el estado final pedido ya es cierto.

### Modelo de datos

Una entrada de llavero por fuente: servicio `iberdrola-cli`, usuario = la fuente (`datadis`,
`ide`, `clientes`). El valor es un **blob JSON** (` Credential`) con `source`, `kind`
(`password` para Datadis/i-DE con usuario y contraseña; `session` para Clientes u otros tokens,
con `expires_at` opcional), `stored_at` y el secreto. Dos operaciones de escritura cubren los dos
formas: `StorePassword` y `StoreSession`. La lectura (`Load`) es para los clientes de fuente de la
parte 2; nunca imprimen el valor.

### Redacción: el contrato de §9

Tres capas, cada una con test propio:

1. **Construcción**: todo error del paquete se crea por `newTyped`, que pasa el mensaje por
   `Redact` antes de devolverlo. Ningún constructor de mensaje recibe un secreto como argumento;
   la regla es que el mensaje lleva operación y fuente, nunca el valor.
2. **Registro en caliente**: al guardar una credencial, el valor entra en un registro en memoria
   (`RegisterSecret`); cualquier texto sobre el que pase `Redact` después (por ejemplo, un detalle
   de backend que la biblioteca o D-Bus hayan ecoado) sale con `[redacted]`. El registro exige
   secretos de 8+ caracteres para no enmascarar palabras ordinarias, tiene tope y es concurrente.
3. **Formas estructurales**: `Redact` enmascara secretos por forma aunque nadie los registrara
   (un token que una fuente acaba de devolver): JWT, `Bearer`/`Basic`, `password=` y cabeceras
   `Cookie`/`Set-Cookie`. Las reglas van en orden y conservan el prefijo («Bearer [redacted]»),
   y el JWT usa la misma forma que el barrido de fixtures de `scripts/check.sh`.

Además, cada tipo sensible implementa `String()`/`GoString()` que devuelven el marcador: ningún
`%v`, `%+v` ni `%#v` de una credencial, de un secreto ni de un `Status` puede sacar el valor **ni
un prefijo** (un prefijo ya es una fuga: permite confirmar por fuerza bruta sin conexión). El
`Status` no lleva campo de valor ni de usuario por construcción; el usuario del identificador
(puede ser un correo o un DNI, dato personal) tampoco. Los tests lanzan secretos sintéticos
realistas (contraseña falsa, token falso, cookie falsa) y afirman que en stdout, stderr y el
sobre JSON de error (§6.3) no aparecen, ni completos ni por prefijo.

Los mensajes de error son en inglés (AGENTS.md §6.4), tipados con la taxonomía de
`internal/output` (§6.3): `auth_required` (código 3) para sin credential y llavero no
disponible, `usage` (código 2) para fuente desconocida o credencial vacía, `auth_failed` para
una credencial demasiado grande para el llavero (límite real de Windows: 2 560 bytes).

### Permiso y confidencialidad

Los valores solo viven en el llavero del sistema, cuya protección es la del sistema (macOS
Keychain, Windows Credential Manager, Secret Service). Nada de este paquete toca el fichero de
config, stdout ni los logs.

## Lo diferido (con dueño)

- **Fallback de fichero**: §7 documenta «si no hay llavero, `$XDG_STATE_HOME/iberdrola-cli/session`
  cifrado con aviso en `doctor`». La ruta ya está reservada (`internal/config.Paths.SessionPath`,
  ADR 0003). El propio fichero queda **diferido a la parte 2** (la capa de comandos, con
  `doctor`), por dos motivos: primero, una vez que el paquete devuelve un error limpio de llavero
  ausente, la decisión de «escribir igualmente en un fichero» es de producto (cifrado, qué
  cifrado, qué aviso) y conviene revisarla con las dos partes vivas; segundo, el aviso de
  `doctor` no existe todavía. El comportamiento actual es honesto: sin llavero, error claro con
  remisión a `doctor`, sin escribir nada a disco.
- **`Logout --all`**, la presentación de `Status` en la CLI y el comando `login`: parte 2 de
  AUTH-01. El paquete expone ya la API por la que las llaman (`StorePassword`, `StoreSession`,
  `Load`, `Status`, `Logout`);

### Nota para Windows

Windows Credential Manager limita el secreto a 2 560 bytes y el servicio a ~30 KiB; la biblioteca
lo devuelve como `ErrSetDataTooBig`, que aquí se traduce a `auth_failed` con mensaje propio. Los
tokens de sesión de las tres fuentes caben de sobra; si una fuente cambiara a cookies grandes,
el límite volverá a la mesa. Los permisos POSIX no aplican (Windows carece de bits de modo),
igual que en el ADR 0003: la protección es la del almacén del sistema.

## Consecuencias

- `internal/auth` es el único paquete que toca llavero, y el árbol puede construir con
  `CGO_ENABLED=0` en los tres sistemas (comprobado con cross-compilación en la tarea).
- Los clientes de fuente de la parte 2 piden la credencial con `Load` y reciben un valor
  `Secret` que no se imprime por accidente.
- Si algún día aparece un backend distinto (por ejemplo el fichero de sesión), entra detrás de la
  propia interfaz `tokenStore` de este paquete, sin cambiar la API.

## Reglas que salieron de la verificación independiente (2026-11-30)

La verificación independiente (AGENTS.md §5.4) encontró cuatro huecos que se cerraron en el mismo PR, y
que quedan como contrato del paquete:

- **El suelo de redacción y el de almacenamiento son el mismo número** (`minSecretLen = 4`). Antes, una
  credencial de 1 a 7 caracteres se guardaba y **no se podía enmascarar**: el paquete conservaba algo que
  no podía proteger. Ahora se rechaza al guardar, con error de uso y mensaje explícito.
- **`json.Marshal(Credential)` nunca lleva el secreto ni el titular.** La serialización real vive en un
  tipo privado (`credentialBlob`) que solo usa el llavero; el tipo público emite `has_secret`. Así, un
  `--json`, un log o una herramienta MCP de la parte 2 no pueden filtrar el valor por accidente.
- **Se valida el blob al leerlo**: si el `source` del blob no coincide con la clave, o no trae un valor
  utilizable, es corrupción (`internal`, exit 1) y se pide volver a iniciar sesión. Un JSON válido pero
  incompleto no se sirve como credencial buena.
- **El titular vacío se rechaza** cuando la credencial es de tipo contraseña: sin cuenta no hay
  credencial.

Límites declarados, que no se tapan: un eco del backend con transformación (`%q`, escapado JSON, cambio
de caja o truncado) no lo cubre la redacción por subcadena; y `Unwrap()` expone la causa cruda aunque
`Error()` esté redactado, así que la parte 2 nunca debe imprimir la cadena de causas (solo `Error()`).
