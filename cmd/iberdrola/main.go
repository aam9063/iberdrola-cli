// Command iberdrola is the entry point of the iberdrola-cli binary.
//
// Since AUTH-01 part 2 (the command tree), the file is a hand-off only: it
// builds the production runtime — the real keyring store behind
// internal/auth, the terminal prompter, the §6.3 error contract of
// internal/output — and lets internal/cli's cobra tree decide everything
// else. Every stream write happens inside internal/output (AGENTS.md 5.1);
// this file only forwards the arguments and terminates with the exit code
// the taxonomy assigns.
package main

import (
	"os"

	"github.com/aam9063/iberdrola-cli/internal/cli"
)

func main() {
	os.Exit(cli.Execute(os.Args[1:]))
}
