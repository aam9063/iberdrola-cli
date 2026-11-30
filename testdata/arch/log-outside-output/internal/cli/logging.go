//go:build ignore

// BAD EXAMPLE for the diagnostics-only-output rule (AGENTS.md 5.1, owner's
// decision of 2026-11-30): the std log package writes to stderr by default, so
// importing it outside internal/output puts a diagnostic on a process stream
// that the project keeps behind one door.
package cli

import (
	"log"
	"log/slog"
)

func probeLog() {
	log.Println("a diagnostic that escapes the boundary")
	slog.Info("the same with the structured logger")
}
