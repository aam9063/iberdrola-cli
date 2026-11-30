//go:build ignore

// LEGITIMATE counterpart inside the same fixture tree: internal/cli going
// through internal/app, the door of docs/ARRANQUE.md 8.2, must produce no
// finding for that rule.
package cli

import "github.com/aam9063/iberdrola-cli/internal/app"

var _ = app.Consumption
