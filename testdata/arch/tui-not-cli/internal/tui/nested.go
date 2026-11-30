//go:build ignore

// BAD EXAMPLE, second shape: a subpackage of internal/cli is the same
// violation as the package itself. The rule matches on the path prefix, not on
// an exact import string.
package tui

import "github.com/aam9063/iberdrola-cli/internal/cli/sub"

var _ = sub.Anything
