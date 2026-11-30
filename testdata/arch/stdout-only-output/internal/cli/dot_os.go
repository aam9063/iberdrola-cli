//go:build ignore

// BAD EXAMPLE for the stdout-only-output rule: a dot import of os binds
// Stdout and Stderr without any selector, so the selector-based check goes
// blind. The import itself is the violation (AGENTS.md 5.1).
package cli

import . "os"

func probeDotOS() {
	_, _ = Stdout.Write([]byte("x"))
}
