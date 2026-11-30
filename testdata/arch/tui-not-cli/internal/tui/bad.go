//go:build ignore

// BAD EXAMPLE for the tui-not-cli rule (docs/ARRANQUE.md 8.2): the TUI is
// its own presentation layer and must not import internal/cli; both consume
// internal/app, and no shared render code is pulled from one into the other.
package tui

import "github.com/aam9063/iberdrola-cli/internal/cli"

var _ = cli.Palette // borrowing the CLI render kit, which 8.2 forbids
