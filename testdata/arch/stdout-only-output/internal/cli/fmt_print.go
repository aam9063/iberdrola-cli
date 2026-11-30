//go:build ignore

// BAD EXAMPLE, file 1 of 3, for the stdout-only-output rule (AGENTS.md 5.1):
// plain fmt printing outside internal/output. The usage text of cmd/, hints
// and diagnostics also go through internal/output, so no fmt.Print* call is
// legal in any other package.
package cli

import "fmt"

// hintBreaksTheRule prints a hint directly to stdout with fmt.
func hintBreaksTheRule() {
	fmt.Println("iberdrola: synthetic hint, like 1.234 kWh of consumption")
}
