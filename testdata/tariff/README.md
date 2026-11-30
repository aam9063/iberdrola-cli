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
- `territory` es `peninsula` o `ceuta-melilla`. Hoy todos los casos son de península: Ceuta y Melilla
  está pendiente de decisión (D-13 en `docs/tarifas.md`).
- `hours_in_day` son 24 salvo en los días de cambio de hora: 23 (`TAR-08`) y 25 (`TAR-09`). Esos dos
  casos **no enumeran horas** a propósito: los instantes los aporta el parser en MODEL-01 y se
  completarán en TAR-01.
- Las horas que no aparecen en el mapa no son cero: son horas sin dato (`missing`, P-04) y no suman.
