//go:build ignore

// LEGITIMATE counterpart: internal/output is the one package allowed to use the
// std log packages, because it owns the process streams (AGENTS.md 5.1). This
// file must produce no finding, so the rule is about the boundary and not about
// the package itself.
package output

import "log"

func legitDiagnostic(msg string) {
	log.Println(msg)
}
