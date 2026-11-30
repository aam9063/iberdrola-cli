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
| H-03 | S4 | inline + explorador de solo lectura | **hecho y firmado**: Datadis go condicionado, i-DE go condicionado, Iberdrola Clientes no-go | `docs/legal.md` |
| H-04 | S4 | humano (titular voluntario) | **bloqueado**: falta el consentimiento en `docs/legal.md` §8 (ADR 0002); el propietario no tiene suministro | — |
| H-05 | S4 | humano | **diferido a la Ola 7** (TUI-02): decidido el 2026-11-30, el banner se diseña donde se integra y se ve en la grabación | — |
| SPIKE-01, SPIKE-02 | S4 | humano | bloqueado por las condiciones 2 de Datadis y 7 de i-DE, que exigen entrar en las cuentas | — |
| SPIKE-03 | S4 | humano | **reservado**: no se ejecuta salvo que se reabra Iberdrola Clientes (D-11) | — |
| SPIKE-04 | S4 | inline | **borrador entregado, pendiente de tu revisión**; dos decisiones abiertas (D-12, D-13) | `docs/tarifas.md`, `testdata/tariff/` |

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
- **L5.** El propietario actualiza los tres documentos y los deja en el repo: `AGENTS.md`, el arranque
  (en la raíz, para sustituir a `docs/ARRANQUE.md`) y `docs/legal.md`, que pasa de citas de segunda
  mano a texto leído en origen y a una **decisión propuesta**: Datadis go condicionado, i-DE go
  condicionado, Iberdrola Clientes no-go por ahora. La v1 queda en Datadis + i-DE (consumo, potencia,
  contador, ICP) y las facturas hibernan. Sigue faltando la firma de cada fila y dos comprobaciones
  dentro de las cuentas del propietario. Al consolidar el arranque se reaplican los seis puntos de
  coherencia del ADR 0001 (`main` por defecto, sin `CLAUDE.md`), que su versión no traía.
- **L6.** El propietario firma las tres filas el 2026-11-30: Datadis go condicionado, i-DE go
  condicionado, Iberdrola Clientes no-go. H-03 queda cerrada. Quedan pendientes las condiciones 2
  (Datadis) y 7 (i-DE), que solo se cumplen dentro de sus cuentas y bloquean sus spikes.
- **L7.** SPIKE-04 ejecutado: `docs/tarifas.md` con la regla del art. 7.3 de la Circular 3/2020 citada
  verbatim y sus fuentes, y diez casos de referencia calculados a mano en `testdata/tariff/`. Dos
  hallazgos: (a) el cambio de hora cae siempre en domingo, así que los días de 23 y 25 horas son valle
  entero y solo hay que acertar el recuento, no el reparto; (b) el art. 7.3 excluye los festivos "que
  no tienen fecha fija", lo que deja el Viernes Santo en ambigüedad (D-12) y no se implementa hasta
  que se decida. También queda abierto dónde vive Ceuta y Melilla (D-13).
- **L8.** El propietario revierte Iberdrola Clientes: «Asumo el riesgo y reabro facturas» (2026-11-30).
  La fila pasa de no-go a **go con riesgo asumido**, escrito como decisión y no como permiso: las
  condiciones de la App no están publicadas, así que nadie puede autorizar; lo que hay es una decisión
  con fecha, nombre y condiciones (solo lectura, sin reclamaciones, sin uso comercial, parada ante
  bloqueo). Se apoya en el precedente de `vodafone-cli`, que lee las facturas de su operador contra la
  API privada de la web. Consecuencia: la v1 cubre las tres fuentes, y SPIKE-03, SRC-04, CMD-03 y
  TUI-05 salen de «reservado». El propietario autoriza además la Ola 1 según §16.

- **L9.** El propietario aclara que **ya no es cliente de Iberdrola** y que quiere la CLI igualmente para
  quien sí lo sea. Eso invalida H-04 y los tres spikes tal como estaban escritos, porque no son
  investigación de escritorio: son captura de respuestas reales. Decisión: la verificación se hace con
  la cuenta de un **titular voluntario** con consentimiento escrito (ADR 0002), con las credenciales
  sin salir de su máquina y con capturas anonimizadas. P-13 no se rebaja: cambia de quién es la cuenta.
  Hasta que exista esa línea en `docs/legal.md` §8, H-04, SPIKE-01/02/03 y `make live` siguen
  bloqueados.
