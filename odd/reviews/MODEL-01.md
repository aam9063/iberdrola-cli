# Review gate · MODEL-01

- **Tarea**: MODEL-01 (modelo normalizado y esquemas, `docs/ARRANQUE.md` §4.1–4.3 y §6.1)
- **Rama**: `ib/model-01-model`
- **Fecha**: 2026-11-30
- **Revisor**: subagente de contexto limpio y solo lectura (`gentle-ai-verify`), con sondas propias
  escritas contra el validador real en una copia del repositorio. El workspace quedó intacto.
- **Alcance**: `internal/model` (supply, consumption, maxpower, decimal y tests), `schemas/` (tres
  esquemas draft 2020-12 + `embed.go`), `testdata/model/` (tres goldens), `docs/adr/0005-contrato-json.md`,
  la sección de esquemas del mapa de funcionalidades y la dependencia `jsonschema/v6` (solo en tests).

## Hallazgos

1. **Importante · `cups_masked` no tenía formato y admitía un CUPS completo.** El campo enmascarado era
   un `string` con `minLength`, así que un CUPS de 26 caracteres escrito por un error del productor
   **validaba** contra los dos esquemas. La regla dura de datos personales quedaba sin contrato
   precisamente en el campo que existe para no filtrarlos. **Corregido**: patrón
   `^ES[0-9A-Z]{4}…[0-9A-Z]{4}$` en las tres propiedades, y mutación que fija el rechazo
   (`a full CUPS cannot pass as masked`). El revisor lo confirmó antes y después con su propia sonda.
2. **Menor · faltaban los acoplamientos inversos.** Los tests solo mutaban «potencia contratada nula con
   `ratio` inventado»; nadie fijaba «potencia conocida con `ratio` nulo» ni «hora `real` con `kwh`
   nulo», así que borrar uno de los dos brazos `if/then` no rompía nada. **Corregido**: dos mutaciones
   nuevas.
3. **Menor · el ADR prometía un día de 25 puntos que el golden no tiene.** **Corregido**: el ADR dice
   ahora lo que hay —la hora repetida dos veces con desplazamientos distintos, fijada por bytes, más una
   hora `missing` y los totales—.
4. **Menor · una fixture imposible**: el golden de máxima traía un máximo de diciembre con
   `data_through` de noviembre. **Corregido**: el máximo pasa a noviembre, y el comentario explica por
   qué una fixture tiene que ser posible.
5. **Menor · «una entrada por periodo»** contradecía a §4.3 (reparto mensual). **Corregido** en el tipo y
   en el esquema: una entrada por **mes y periodo**.

## Observaciones aceptadas sin cambio

- `Unmarshal` es más tolerante que el `pattern` del esquema (`" 0.480"`, `"+1.500"`). Es la lectura de
  goldens, no la salida publicada; la salida va siempre por `MarshalJSON`, que emite la forma estricta.
- Los enums de `meta.source` y `sources` ya incluyen `clientes`, fuente de la Ola 4 con riesgo asumido
  firmado. Es una congelación de algo sin implementar, y está registrada como tal.
- `jsonschema/v6` es dependencia **solo de test** (verificado con `go mod tidy -diff` sin cambios y
  `grep` en código no-test: cero).

## Evidencia de verificación

- `bash scripts/check.sh --strict` → verde (gofmt, build, vet, staticcheck, govulncheck ×2,
  arquitectura, escaneo de fixtures, anti-float sobre `internal/model`, toda la suite).
- `go test ./internal/model -count=1 -v` → 17 tests y 10 subtests de mutación en verde; con las
  correcciones, los tres casos nuevos pasan.
- Sondas del revisor contra el validador real: hora `missing` con `kwh: "0.000"` **rechazada**; hora
  `real` con `kwh: null` rechazada; `date-time` sin desplazamiento rechazado; campo inventado rechazado;
  `schema_version` como cadena rechazado; CUPS de 26 caracteres en el campo enmascarado **rechazado tras
  la corrección**.
- Golden de consumo: la hora repetida del 26 de octubre aparece dos veces (`+02:00` y `+01:00`) con bytes
  distintos, y los totales suman solo `real` + `estimated` (la `missing` no aporta cero).
- `CGO_ENABLED=0 go build ./...` verde; `gofmt -l .` limpio.
- No verificable aquí: `iberdrola schema <comando>` (es AGENT-01), fuentes reales (`make live`) y
  benchmarks (no hay parser afectado).

## Veredicto

**Aprobado con correcciones, aplicadas en el mismo PR.** El hallazgo importante era el único que dolía:
el contrato se congela antes de ver una respuesta real, y ese campo era la puerta por la que un CUPS
completo podía colarse con el esquema en verde.

---

## Seguimiento de D-13 (2026-11-30): `territory`

El propietario decidió soportar Ceuta y Melilla. El suministro gana un campo `territory` **obligatorio**
con dos valores (`peninsula-balears-canarias`, `ceuta-melilla`), porque la Circular 3/2020 define
exactamente dos tablas de periodos y un reparto con la equivocada es un número plausible y falso.

**Verificación de este añadido:**

- `territory` está en el tipo, en el esquema (`enum` de dos valores, dentro de `required`, en la única
  definición que usan los dos documentos que la referencian: `#/$defs/supply`) y en el golden.
- Dos mutaciones nuevas: **sin** `territory` se rechaza (no se infiere del `distributor`) y un territorio
  inventado (`canarias-only`) se rechaza.
- `bash scripts/check.sh --strict` verde y `go test ./internal/model` verde.

**Y una nota de procedimiento, porque es un error mío:** el commit de este cambio lo hice sobre `dev` en
vez de sobre una rama, saltándome el flujo que el propio proyecto exige. Lo detecté al ver que el push
no salía, lo moví a `ib/model-13-territory` conservando el commit y devolví `dev` a su commit mergeado.
No se perdió nada, pero el atajo existió y queda escrito.
