# ADR 0003 — Configuración en XDG, permisos y escritura atómica

- **Estado**: aceptado
- **Fecha**: 2026-11-30
- **Tarea**: CORE-02
- **Relaciona con**: `docs/ARRANQUE.md` §7 (configuración y almacenamiento), §8.1 (stack),
  §8.2 (capas) y D-03 (Datadis primero)

## Contexto

CORE-02 pide que `internal/config` sea el único sitio que responde «¿dónde vive esto en esta
máquina?» y el único que escribe configuración a disco, con las garantías del §7. Quedaba sin
decidir qué convenciones exactas aplicar en los tres sistemas operativos, qué hacer con los
permisos en Windows, con qué técnica se escribe el fichero y cuánto del contenido del §7 se
modela de verdad hoy.

## Decisión

### Tabla de rutas

| Qué | Variable XDG | Valor resuelto | Fallback (variable sin definir) |
|---|---|---|---|
| Config | `XDG_CONFIG_HOME` | `$XDG_CONFIG_HOME/iberdrola-cli/config.toml` | Linux/macOS: `$HOME/.config`; Windows: `%AppData%` |
| Tokens de sesión (sin llavero) | `XDG_STATE_HOME` | `$XDG_STATE_HOME/iberdrola-cli/session` | Linux/macOS: `$HOME/.local/state`; Windows: `%AppData%` |
| Base de datos | `XDG_DATA_HOME` | `$XDG_DATA_HOME/iberdrola-cli/iberdrola.db` | Linux/macOS: `$HOME/.local/share`; Windows: `%AppData%` |
| Caché | `XDG_CACHE_HOME` | `$XDG_CACHE_HOME/iberdrola-cli/` | Linux/macOS: `$HOME/.cache`; Windows: `%LocalAppData%` |

Los fallbacks son las convenciones del sistema operativo, como hacen `os.UserConfigDir` y
`os.UserCacheDir`: en Windows nunca se inventan directorios con punto al estilo XDG. El valor de
un `XDG_*` relativo se ignora, como exige la especificación XDG de los directorios base.

Una función resuelve las cuatro (`ResolvePaths`), inyectable con una tabla de entorno
(`EnvLookup`); ningún global lee el entorno al importar, así que los tests apuntan `HOME` y los
`XDG_*` a directorios temporales. `ResolvePaths` no toca el sistema de ficheros; crear los
directorios es `EnsureDirs`, idempotente.

Los ficheros session/data/cache no se crean en esta tarea: crearlos y usarlos es de
`internal/store` (datos) y `internal/auth` (sesión); aquí solo se responde dónde viven.

### Permisos

- Config: `0600`, porque guarda alias de suministros, es decir, datos personales.
- Directorios: `0700`, idem.
- **Windows**: los permisos se anotan como *best effort* en el ADR y en los doc comments: el
  `chmod` de Go sobre Windows no reproduce los modos POSIX y el código no pretende lo contrario.
  Los tests de permisos se saltan en Windows con esa razón documentada (y el conjunto de tests
  de `scripts/check.sh` corre en la matriz Linux/macOS, donde sí corren).

### Escritura atómica

`Save` escribe configuración así: serializa con `go-toml/v2`, escribe a un fichero temporal en
el **mismo directorio** destino, `Sync` (fsync), cierra, fija `0600` y `os.Rename` sobre el
destino. Un fallo en cualquier punto anterior no renombra nada y deja el fichero anterior intacto;
el nombre del temporal se limpia con un `defer`. Hay tests de que una escritura que falla
(directorio de destino en solo lectura, POSIX) conserva el fichero previo byte a byte y no deja
temporales.

### Parseo y taxonomía de errores

- `Load` lee el fichero con `go-toml/v2` estricto (`DisallowUnknownFields`: una errata silenciosa
  es un fallo de configuración invisible) y mezcla sobre los valores por defecto compilados
  (`Default`): un fichero que solo fija `source = "ide"` mantiene el resto de D-03.
- Un fichero ausente **no es error**: devuelve los valores por defecto.
- Un TOML malformado, una clave desconocida o una regla violada es un `usage` (código 2) de la
  taxonomía de `internal/output` (§6.3), justificación: el fichero es entrada del usuario, como
  un flag mal puesto. Que los permisos POSIX del fichero sean más anchos que `0600` también es
  `usage`, con la orden de arreglo en el mensaje. Un fallo de lectura/`stat` real se queda como
  error interno (código 1).
- Los mensajes de error nunca incluyen el contenido del fichero; solo la ruta. Hay un test.

### Alcance de la configuración (lo diferido)

El §7 nombra: preferencia de fuentes, alias, sinks y umbrales. Se modela conscientemente solo:

- `source`: por defecto `datadis` por D-03, `ide` como alternativa; validado contra ese conjunto.
- `aliases`: pares alias→identificador de suministro; claves con identificador seguro
  (1–64 letras/dígitos/`.`/`-`/`_`, empezando por letra o dígito) y valores no vacíos. Sin
  consumidor todavía, se valida lo mínimo honesto.

**Diferido con dueño**: `sinks` y umbrales de notificación. §7 los nombra pero hasta que exista
`internal/watch` (WATCH-01) ningún código los lee; modelarlos hoy obligaría a inventar campos sin
consumidor, exactamente lo que CORE-02 prohíbe. El struct se ampliará en esa tarea.

### Sin secretos

`internal/config` nunca lee, escribe ni registra credenciales (P-06): credenciales y tokens van
al llavero vía `internal/auth`, y el paquete lo lleva en su comentario de documentación.

## Consecuencias

- Todo el árbol puede preguntar por rutas locales con `internal/config`, y solo este paquete
  escribe configuración; los tests apuntan el entorno a temporales.
- La tabla de rutas del §7 tiene una implementación comprobada, incluyendo fallbacks de los tres
  sistemas operativos, con la excepción Windows documentada aquí.
- La verificación de permisos POSIX y de la escritura atómica corre en la matriz Linux/macOS del
  CI; en la máquina Windows del propietario se ejecutan los tests no de permisos.
- EXT-01/WATCH-01 deberán ampliar el struct con sinks y umbrales, reusando el patrón de merge
  sobre `Default()`; no hay que rehacer nada de las rutas ni de la escritura.
