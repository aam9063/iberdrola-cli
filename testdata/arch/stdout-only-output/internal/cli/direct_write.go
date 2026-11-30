//go:build ignore

// BAD EXAMPLE, file 3 of 4, for the stdout-only-output rule: a direct write
// on the process stream. Only internal/output may call Write on
// os.Stdout/os.Stderr; colour detection and other metadata reads stay legal.
package cli

import "os"

// writeBreaksTheRule writes bytes straight onto os.Stdout.
func writeBreaksTheRule(b []byte) {
	os.Stdout.Write(b) //nolint:errcheck // the violation itself
}
