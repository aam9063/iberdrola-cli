# iberdrola-cli

> **Status: pre-alpha, design phase.** There is no code yet. The repository holds the design
> document (`docs/ARRANQUE.md`, in Spanish) and the operating manual for the AI agents that build it
> (`AGENTS.md`). Nothing here is installable, and nothing here talks to a real account.

A single Go binary that reads your own electricity supply data — hourly consumption, maximum
demanded power, meter reading, ICP state and bills — and serves it in four ways that all read
through the same `internal/app` layer:

- **readable Spanish text** (the default),
- **`--json`** with a stable contract for agents,
- **MCP** (`iberdrola mcp`, stdio) for Claude, Cursor, Codex or Pi,
- **a TUI** (`iberdrola` with no arguments in a terminal).

## Sources

| Source | Who it is | What it holds |
|---|---|---|
| Datadis | Platform run by the Spanish distributors | Supplies, hourly consumption, max power |
| i-DE | Iberdrola's distributor | Meter reading, ICP state, consumption, generation |
| Iberdrola Clientes | Iberdrola's retailer | Bills and contract — **risk accepted, no published terms** |

That last row is honest about what it is: Iberdrola Clientes does not publish terms of use for its
client area, so there is no written permission to point at. The project owner accepted the risk
knowingly, on the same conditions as everything else here — own account, read-only, no commercial
use, and a hard stop on `429`, `403` or a captcha. `docs/legal.md` records it as a decision, not as
authorisation.

Supplies are keyed by CUPS, shown masked by default (`ES0021…AB1F`) and addressable by a local
alias you choose (`casa`).

## What it will promise

- **Read-only.** No command and no MCP tool changes anything in your account: no power changes, no
  tariff changes, no ICP rearm, no meter submissions, no payments.
- **Credentials only in the system keychain.** Never in the config file, logs, errors, fixtures or
  the MCP protocol. Logging in happens only in the interactive CLI.
- **Your data stays on your machine**, except towards the source itself and the notification sinks
  you configure. Alerts carry an alias and a figure, never a CUPS, an address or a holder name.
- **No advice.** It shows figures and comparisons. It never tells you to switch tariff, power or
  supplier.
- **Honest freshness.** If yesterday's data has not arrived yet (Datadis normally lags by two or
  more days), it says so instead of presenting an incomplete day as complete. An hour with no data
  is `missing`, never `0`.
- **Exact decimals** for energy and money. No `float64` in the model, tariff or render paths.
- **Courtesy towards the sources.** Aggressive caching, minimum intervals, and a hard stop on `429`,
  `403` or a captcha. Captchas and second factors are never automated.

## Legal gate

Datadis, i-DE and Iberdrola Clientes do not publish a third-party API for this. Their terms of use
were read before any access code was written, and the decision lives, per source, in
`docs/legal.md` — with the conditions each one imposes:

| Source | Status |
|---|---|
| Datadis | Go, conditioned (own account only, read-only, courtesy limits, no data brokerage) |
| i-DE | Go, conditioned (own account with the advanced profile, no commercial use, honest `User-Agent`, stop on `429`/`403`/captcha) |
| Iberdrola Clientes | Go with **accepted risk**: no published terms exist, so nobody can grant permission; the owner decided to take it knowingly |

The workspace owner signs each row; until then that source stays closed.

## Not affiliated

Independent project, **not affiliated with, endorsed by or supported by Iberdrola, i-DE or
Datadis**. No corporate logos or colours are used; the name follows the `vodafone-cli` convention.

## Documentation

| Document | Contents |
|---|---|
| `docs/ARRANQUE.md` | Design and backlog (Spanish) |
| `docs/adr/` | Architecture decision records |
| `AGENTS.md` | How AI agents work in this repository (Spanish) |

## License

MIT. See `LICENSE`.
