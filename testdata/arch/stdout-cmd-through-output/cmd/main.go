//go:build ignore

// LEGITIMATE counterpart for the stdout-only-output rule: the documented
// exception for the main package of cmd/. os.Stdout and os.Stderr appear as
// ARGUMENTS of internal/output calls (the write itself happens inside
// output), and os.Exit terminates the process — which the checker treats as
// process termination, not a stream write. Scanning this file must produce
// NO finding.
package main

import (
	"os"

	"github.com/aam9063/iberdrola-cli/internal/output"
)

// run streams usage text and a diagnostic note exactly like cmd/iberdrola
// does, then exits.
func run() {
	_ = output.Plain(os.Stdout, "iberdrola: synthetic usage note\n")
	output.Diag(os.Stderr, "iberdrola: synthetic diagnostic note")
	os.Exit(2)
}
