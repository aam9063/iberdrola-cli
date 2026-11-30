# Ola 1 — Núcleo: esqueleto, contrato de salida y restricciones duras

Documento de la Ola 1 (§14 y §16 de `docs/ARRANQUE.md`). Autorizada por el propietario el 2026-11-30.
La Ola 0 está cerrada salvo las dos condiciones de la puerta legal que solo el propietario puede
cumplir dentro de sus cuentas; ninguna tarea de esta ola toca las fuentes, así que no depende de ellas.

## Specs

- **S1.** Orden de la ola (§16, literal): «1. OPS-01, copiando y adaptando lo que ya funciona en
  trafico-cli. 2. Cuando cierre, en paralelo si las superficies son disjuntas: CORE-01, CORE-02 y
  ARCH-01. 3. Después: AUTH-01 (riesgo alto, verificador independiente) y OPS-02.»
- **S2.** «Ninguna tarea se cierra sin verificar en el binario y adjuntar la evidencia.»
- **S3.** «`make check` en verde y review gate con informe en `odd/reviews/<ID>.md`.»
- **S4.** «Ningún test toca la red ni usa credenciales reales.»
- **S5.** «Git: rama `ib/<id>-<slug>` desde `dev`, Conventional Commits con el ID, rebase, PR contra
  `dev` y merge a `dev` solo con el CI en verde. Nunca `main`.»
- **S6.** «Si la tarea es grande, `odd/tasks/<id>-<slug>.md` antes de escribir código.»
- **S7.** No se crea `CLAUDE.md` (`docs/adr/0001-workflow.md`). `main` es la rama por defecto y todo PR
  se abre con `--base dev` explícito.
- **S8.** Prefijos admitidos por el review gate (§12): `H|SPIKE|OPS|CORE|ARCH|AUTH|SRC|MODEL|TAR|CMD|MCP|TUI|WATCH|STORE|AGENT|EVAL|QA|REL|REF|CHORE`.
- **S9.** `make` no está instalado en la máquina Windows del propietario (AO-2 del ADR 0001): el bucle
  local usa `bash scripts/check.sh`, y el `Makefile` es la interfaz para el CI y para quien lo tenga.

## Tasks

| ID | Specs | Ruta | Estado | Commit |
|---|---|---|---|---|
| OPS-01 | S1, S3, S7, S8, S9 | inline + worker | en curso | — |
| CORE-01 | S1, S2 | — | pendiente tras OPS-01 | — |
| CORE-02 | S1, S2 | — | pendiente tras OPS-01 | — |
| ARCH-01 | S1, S3 | — | pendiente tras OPS-01 | — |
| OPS-02 | S1, S8 | — | pendiente | — |
| AUTH-01 | S1, S2 | — | pendiente (riesgo alto: verificador independiente) | — |

## Detalle de OPS-01

Copiar y adaptar de trafico-cli (commit `4e5d19d`) lo que ya funciona, sin reinventar:

- `Makefile` con `build`, `test`, `check`, `golden`, `bench`, `live` (este último solo para el humano).
- `scripts/check.sh`: gofmt, build, vet, staticcheck, govulncheck, tests. Los ganchos para lo que
  todavía no existe (test de arquitectura, fixtures sin datos personales, anti-float, `docs/cli-spec`)
  se escriben de forma que **no fallen por ausencia**: se activan cuando el paquete exista, y cada uno
  se enciende en su tarea (ARCH-01, CORE-01).
- `scripts/require_review.sh` con los prefijos de S8, tolerante a que todavía no haya informes.
- `.github/workflows/ci.yml` (matriz Linux/macOS/Windows + job `review-report`) y `release.yml`
  (GoReleaser al etiquetar `v*` en `main`).
- `.goreleaser.yaml`, `install.sh` con verificación de SHA-256.
- `odd/reviews/_template.md` y `odd/reviews/README.md`.
- `go.mod` con el módulo `github.com/aam9063/iberdrola-cli` y `cmd/iberdrola/main.go` mínimo, para que
  `go build` y `go vet` tengan algo que compilar.
- `.gitignore` ampliado (`bin/`, `dist/`, cobertura de tests) sin tocar `.atl/`.

Fuera de OPS-01: cualquier comando real, cualquier render, cualquier acceso a fuentes.

## Log

- **L1.** Autorización del propietario (2026-11-30), opción elegida: «Ola 1 según §16». Texto de
  referencia en `docs/ARRANQUE.md` §16, cuyo orden y reglas se copian en S1 a S6 sin paráfrasis.
- **L2.** En la misma conversación, el propietario revierte Iberdrola Clientes (riesgo asumido) y eso
  devuelve la Ola 4 a activa. No cambia el orden de esta ola, pero OPS-01 debe dejar el CI preparado
  para la matriz de tres SO que SRC-04 necesitará.
