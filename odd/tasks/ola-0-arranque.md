# Ola 0 — Harness, repositorio y puerta legal

Documento de funcionalidad de la Ola 0 (§14 de `docs/ARRANQUE.md`). Nada de código de acceso a las
fuentes se escribe hasta que la puerta legal (H-03) esté firmada. Este documento manda sobre el
orden de los commits de la ola; el detalle técnico de cada decisión vive en `docs/adr/`.

## Specs

- **S1.** `main` es la rama por defecto del repositorio, siempre. Anula `docs/ARRANQUE.md` §0.3 y
  §10.4, que dicen `dev`.
- **S2.** No se crea `CLAUDE.md`. El harness es Pi; el manual de agentes es `AGENTS.md`.
- **S3.** El resto del arranque se acepta tal cual: `docs/ARRANQUE.md` como fuente de verdad dentro
  de `docs/`, `LICENSE` MIT con titular `aam9063`, `README.md` en inglés y normalización de finales
  de línea (`.gitattributes` + `eol=lf`) para no ensuciar los diffs en Windows.
- **S4.** Alcance ejecutable de la Ola 0: H-01 (harness y ADR de flujo) y H-02 (repositorio y reglas
  de protección) se ejecutan; H-03 se investiga y se redacta para firma humana; H-04 (cuentas),
  H-05 (imagen del banner) y los cuatro SPIKE quedan bloqueados por H-03 y por los datos del titular.
- **S5.** Idioma: documentación (`docs/`, `odd/`, ADR) en español; código, comentarios, nombres de
  tests, commits y mensajes de error en inglés; `README.md` en inglés (`AGENTS.md` §6.4).
- **S6.** `main` solo la mueve el humano. Cada tarea nace de `dev` en `ib/<id>-<slug>`, se abre como
  PR contra `dev` y se mergea con el CI en verde (`AGENTS.md` §6.1).

## Tasks

| ID | Specs | Ruta | Estado | Commit |
|---|---|---|---|---|
| H-01 | S4, S5 | inline | hecho | `de8bc5e` — `docs/adr/0001-workflow.md`, este documento |
| H-02 | S1, S2, S3, S6 | inline | hecho | `fb8049b` — `docs/ARRANQUE.md`, `LICENSE`, `README.md`, `.gitattributes`; protección activa en `main` y `dev` |
| H-03 | S4 | inline + explorador de solo lectura | **borrador entregado, esperando firma** | `docs/legal.md` (rama `ib/h-03-legal-gate`, PR abierto a propósito) |
| H-04 | S4 | humano | bloqueado por H-03 | — |
| H-05 | S4 | humano | bloqueado por H-03 | — |
| SPIKE-01..04 | S4 | humano | bloqueado por H-03 y H-04 | — |

## Log

- **L1.** «Aqui tienes los docs de arranque y el AGENTS.md para que sepas en qué y como vamos a
  trabajar. Antes de nada sube main y dev al repo remot y main como default branch. Sé que eso viola
  las reglas pero es el push inicial y el proyecto está vacío no hay peligro alguno. Solo quiero que
  lo hagas para que esté todo al dia»
- **L2.** «Main es la rama por defecto siempre. CLAUDE.md no ya que estamso en pi. Lo demas ok.
  Empieza»
- **L3.** Decisión de hoy: el push inicial ya está hecho (commit `1e5474f`, `main` por defecto). La
  Ola 0 empieza por H-01 y H-02; H-03 se entrega como borrador y la puerta se cierra con la firma
  humana por fuente.
- **L4.** Hallazgo de H-03: los tres dominios oficiales devuelven 403/503 a cualquier descarga que no
  sea de un navegador, así que un agente no puede cerrar la puerta legal por sí mismo. `docs/legal.md`
  entrega citas de segunda mano (marcadas), las preguntas abiertas por fuente y una tabla de decisión
  vacía para firmar. El PR de H-03 se deja abierto: la tarea no está cerrada.
