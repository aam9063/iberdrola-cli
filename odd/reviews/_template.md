# Informe de review: <ID-TAREA>

- **Reviewer:** <subagente de review de contexto limpio, solo lectura; modelo usado>
- **Fecha:** <AAAA-MM-DD>
- **Alcance revisado:** <rango de diff, por ejemplo `dev..<sha>`>

<!-- Review en una pasada de contexto limpio y solo lectura (AGENTS.md §6.2).
     Los hallazgos siguen el orden: corrección; credenciales y datos personales;
     solo lectura; fidelidad a la fuente y frescura; contrato JSON, códigos de
     salida y paridad MCP; salida legible y TUI (ancho, alineación, símbolos de
     estado, ASCII, horas sin dato como hueco); zonas horarias; simplicidad;
     tests; evidencia de verificación en el binario (sin ella, no hay aprobado).
     Conserva los dos encabezados de abajo tal cual: la puerta de CI
     (scripts/require_review.sh) los compara literalmente. -->

## Hallazgos

| Severidad | Archivo:línea | Hallazgo | Propuesta |
|---|---|---|---|
| <blocker\|major\|minor\|nit> | <ruta>:<línea> | <qué está mal> | <propuesta concreta, o `REF-<n>` si va al backlog> |

## Veredicto

<approve / approve after one correction round / reject — y en una o dos
frases, por qué.>

### No verificado

<Lo que esta review no comprobó: por ejemplo comportamiento con las fuentes
reales (`make live`), el runner de Windows, rendimiento en otro hardware, todo
lo que quede fuera del diff.>
