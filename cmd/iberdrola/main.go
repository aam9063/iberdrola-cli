// Command iberdrola is the entry point of the iberdrola-cli binary.
//
// Minimal skeleton (OPS-01): it only accepts --help. It exists so that go
// build and go vet have something to compile; it does NOT pretend any real
// command exists. When the cobra command tree lands (CMD-01), this file will
// hand over to internal/cli, as trafico-cli does.
//
// Every stream decision goes through internal/output (AGENTS.md 5.1: stdout
// is written only there; ARCH-01 will enforce it). CORE-01 delivered
// output.Plain for the usage text and output.Diag for the stderr note, and
// the behaviour stays byte-identical to the OPS-01 stub: --help (or -h)
// prints usage on stdout and exits 0, anything else prints usage on stdout,
// a note on stderr and exits 2.
package main

import (
	"os"

	"github.com/aam9063/iberdrola-cli/internal/output"
)

// usage is the text the OPS-01 stub prints; CMD-01 replaces it.
const usage = `iberdrola — reads your own electricity supply data from Datadis and i-DE.

Independent project, not affiliated with Iberdrola, i-DE or Datadis.

No commands are implemented yet.
Usage:

  iberdrola --help    print this help and exit 0

`

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "--help" || os.Args[1] == "-h") {
		// A failed write on a healthy terminal is not reachable enough to
		// matter; there is no error envelope yet before the command tree.
		_ = output.Plain(os.Stdout, usage)
		return
	}
	_ = output.Plain(os.Stdout, usage)
	output.Diag(os.Stderr, "iberdrola: no commands are implemented yet")
	os.Exit(2)
}
