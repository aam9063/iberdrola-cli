//go:build ignore

// BAD EXAMPLE, file 4 of 4, for the stdout-only-output rule: handing a
// process stream to another package. fmt.Fprint onto os.Stderr is a write
// whose target escapes internal/output, refused as a hand-off.
package cli

import (
	"fmt"
	"os"
)

// handOffBreaksTheRule gives a process stream to fmt for writing.
func handOffBreaksTheRule(msg string) {
	fmt.Fprint(os.Stderr, msg) //nolint:govet // the violation itself
}
