// Package cli holds the render primitives every legible output is built on
// (docs/ARRANQUE.md 5.2): the es-ES number format, Madrid time and weekday
// names, text bars, status symbols, the aligned table, the narrow card
// layout, the wrap helper, and the environment-quiet palette. It is generic
// on purpose: no domain type lives here (the model is MODEL-01); command
// renderers assemble them, always with labels in Spanish and Madrid times.
//
// The structure follows trafico-cli (github.com/aam9063/trafico-cli, commit
// 4e5d19d) internal/cli: a shared vocabulary in render.go and per-area
// renderers beside it. Here the equivalent shared vocabulary is format.go,
// bars.go, symbols.go, palette.go, table.go and wrap.go; GoldenTest drives
// fixtures under testdata/render.
package cli
