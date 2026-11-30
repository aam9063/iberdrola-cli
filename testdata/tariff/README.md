# Casos de referencia de `internal/tariff`

Cada fichero es un caso calculado **a mano** a partir de la regla de `docs/tarifas.md`: la fecha, el
territorio y el consumo, con el reparto esperado por periodo escrito por una persona. Ese es su
valor: si el código y el caso discrepan, el sospechoso es el código.

**Regla dura:** no se modifica un caso de referencia para que pase un test (`AGENTS.md`). Si la regla
cambia, cambia primero `docs/tarifas.md`, con su motivo, y después se añade un caso nuevo; el viejo se
queda o se retira con la explicación escrita.

## Formato

```json
{
  "id": "TAR-01",
  "description": "qué comprueba, en una línea",
  "date": "2026-11-18",
  "weekday": "wednesday",
  "territory": "peninsula",
  "timezone": "Europe/Madrid",
  "hours_in_day": 24,
  "kwh_every_hour": "1.000",
  "expected": {
    "hours": {"punta": 8, "llano": 8, "valle": 8},
    "kwh": {"punta": "8.000", "llano": "8.000", "valle": "8.000", "total": "24.000"}
  }
}
```

- `kwh_every_hour` es un atajo para el consumo plano del día; `hours` es un mapa `"HH:MM"` → kWh para
  los casos con horas concretas. Un caso usa una forma u otra, nunca las dos.
- Los kWh son **cadenas decimales**, nunca números en coma flotante (P-09).
- `territory` es `peninsula` (atajo de `peninsula-balears-canarias`, tabla propia de Península, Balears
  y Canarias) o `ceuta-melilla`. Los casos TAR-13 y TAR-14 son de Ceuta/Melilla (D-13, cerrada el
  2026-11-30 en `docs/tarifas.md`).
- `hours_in_day` son 24 salvo en los días de cambio de hora: 23 (`TAR-08`) y 25 (`TAR-09`). Esos dos
  casos **no enumeran horas** ni consumo a propósito: el test de referencia deriva los instantes
  reales de la fecha y de `hours_in_day` con el calendario Europe/Madrid real (la base tz que usa el
  propio paquete), y el consumo plano es 1.000 kWh por hora. Los expectados **están a mano** (23 y
  25), que es lo que fija el caso; los instantes no se inventan offset alguno.
- Los cuatro casos añadidos en TAR-01 (TAR-11 a TAR-14) vienen de las decisiones D-12 (Viernes Santo
  y festivo trasladado **no** son valle) y D-13 (tabla propia de Ceuta/Melilla).
- Las horas que no aparecen en el mapa no son cero: son horas sin dato (`missing`, P-04) y no suman.
