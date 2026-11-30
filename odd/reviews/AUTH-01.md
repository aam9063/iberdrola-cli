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
