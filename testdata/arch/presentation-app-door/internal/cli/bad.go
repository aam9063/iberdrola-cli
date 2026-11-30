//go:build ignore

// BAD EXAMPLE for the presentation-app-door rule (docs/ARRANQUE.md 8.2):
// internal/cli must not import internal/source; it reaches data only through
// internal/app. The import path is the real module path, which is why the
// tests scan this tree with the real module name.
package cli

import "github.com/aam9063/iberdrola-cli/internal/source"

var _ = source.Supplies // reaching straight for the source, bypassing app
