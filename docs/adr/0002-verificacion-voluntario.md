# ADR 0002 — Verificación con la cuenta de un titular voluntario

- **Estado**: aceptado
- **Fecha**: 2026-11-30
- **Tarea**: H-04, SPIKE-01, SPIKE-02, SPIKE-03

## Contexto

El propietario del repositorio no tiene suministro con Iberdrola, i-DE ni Datadis. El proyecto, en
cambio, está diseñado para leer **los datos del titular que ejecuta la CLI**: así lo dicen las tres
filas firmadas de `docs/legal.md` («solo la cuenta del propio titular»), así lo dice P-07 y así lo
exige `AGENTS.md` §1, que no permite cerrar una tarea sin verificar en el binario contra la fuente
real.

Sin acceso a una cuenta real, tres cosas se caen a la vez:

1. **H-04** (cuentas) no se puede ejecutar.
2. **SPIKE-01, SPIKE-02 y SPIKE-03** pierden su razón de ser: no son investigación de escritorio,
   son captura de respuestas reales para construir `docs/fuentes.md` y `testdata/<fuente>/`.
3. **`make live`** desaparece, y con él la única comprobación de que el parser sigue casando con la
   fuente.

La alternativa —escribir los parsers contra lo que documentan clientes de terceros— obliga a cambiar
P-13 («verificar, no suponer») y produce un producto que promete compatibilidad que nadie ha
comprobado. Se descartó por decisión del propietario.

## Decisión

La verificación se hace con **la cuenta de un titular voluntario**: una persona física titular de un
suministro, que **consiente por escrito** usar su cuenta para validar esta CLI, con estas reglas:

- **El consentimiento se registra** en `docs/legal.md` (§8) con nombre, fecha, qué se autoriza y qué
  no. Sin esa línea no se ejecuta ningún spike ni `make live`.
- **Las credenciales no salen de la máquina del titular.** La CLI nunca las envía a nadie; el
  voluntario las introduce en su propio equipo cuando ejecuta la captura.
- **La captura la ejecuta el titular** en su máquina (o el desarrollador, sentado delante de ella y
  con el titular presente). Nunca se piden credenciales por chat, correo ni fichero compartido.
- **Lo que viaja son capturas anonimizadas**, pasadas por `scripts/scrub-fixtures.sh` y verificadas
  por el escaneo de `scripts/check.sh`. Nunca la cuenta, nunca el token, nunca el CUPS sin enmascarar.
- **La cuenta sigue siendo del titular**: las filas firmadas no cambian de condición porque el
  ejecutor sea otro; lo que cambia es quién ejecuta, no a quién se accede.
- **Se puede revocar en cualquier momento.** Si el voluntario retira el consentimiento, se deja de
  usar la cuenta, se borran sus fixtures y las tareas que dependían de ella vuelven a bloqueado.

## Consecuencias

- H-04, los tres spikes y `make live` quedan **bloqueados hasta que exista la línea de consentimiento**
  en `docs/legal.md` §8. Ese es el estado de hoy.
- Los fixtures de `testdata/datadis/`, `testdata/ide/` y `testdata/clientes/` se capturan de esa
  cuenta y se anonimizan antes de entrar en el repositorio.
- El proyecto no puede prometer en el README que está verificado hasta que esa captura exista; y
  cuando exista, el README dirá contra qué cuenta y en qué fecha, sin identificarla.
- Si no aparece ningún voluntario, las salidas son las que ya se evaluaron y se rechazaron por ahora
  (construir a ciegas con un ADR que rebaje P-13, o replantear la v1 sin fuentes reales). Este ADR no
  las autoriza: las deja como decisión abierta del propietario.
- La regla P-13 no se toca. Este ADR no rebaja ninguna verificación: cambia de quién es la cuenta.
