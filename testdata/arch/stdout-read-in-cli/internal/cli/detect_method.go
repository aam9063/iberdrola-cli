//go:build ignore

// LEGITIMATE counterpart, second shape: calling a metadata method on the
// stream directly (Stat, Fd, Name) reads it. Refusing that would push the next
// person to disable the rule instead of writing render code.
package cli

import "os"

func isTerminalDirect() bool {
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
