// Command iberdrola is the entry point of the iberdrola-cli binary.
//
// Minimal skeleton (OPS-01): it only accepts --help. It exists so that go
// build and go vet have something to compile; it does NOT pretend any real
// command exists. When the cobra command tree lands (CORE-01, CMD-01), this
// file will hand over to internal/cli, as trafico-cli does.
// Usage text lives here only until CORE-01. AGENTS.md §5.1 requires stdout to
// be written from internal/output and forbids fmt.Print* elsewhere; this stub
// predates that package, and ARCH-01 is the test that will enforce it. Debt
// recorded in odd/tasks/ola-1-nucleo.md (OPS-01, hallazgo 4 de la review).
package main

import (
	"fmt"
	"os"
)

const usage = `iberdrola — reads your own electricity supply data from Datadis and i-DE.

Independent project, not affiliated with Iberdrola, i-DE or Datadis.

No commands are implemented yet.
Usage:

  iberdrola --help    print this help and exit 0

`

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "--help" || os.Args[1] == "-h") {
		fmt.Fprint(os.Stdout, usage)
		return
	}
	fmt.Fprint(os.Stdout, usage)
	fmt.Fprintf(os.Stderr, "iberdrola: no commands are implemented yet\n")
	os.Exit(2)
}
