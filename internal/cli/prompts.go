package cli

import (
	"bufio"
	"os"
	"strings"

	"golang.org/x/term"
)

// promptIO is what the interactive commands read through: one line with echo
// (the account name) and one secret without echo (the password, a session
// token). The seam keeps every test terminal-free and keeps the secret away
// from flags, pipes and logs by construction (P-06).
type promptIO interface {
	// Interactive reports whether stdin can be read interactively (a
	// character device, not a pipe or a file). The login commands refuse to
	// read a secret from anything else.
	Interactive() bool
	// Line reads one line after writing prompt.
	Line(prompt string) (string, error)
	// Secret reads one secret after writing prompt, WITHOUT echoing it.
	Secret(prompt string) (string, error)
}

// newPrompter builds the production prompter over stdin. Prompt lines are
// diagnostics (P-01): they route through the runtime's stderr path, never
// stdout.
func newPrompter(rt *runContext) promptIO { return terminalPrompter{diag: rt.writeStderr} }

// terminalPrompter talks to the real stdin: x/term ReadPassword turns echo
// off while a secret is being typed and restores it afterwards. On Windows
// (and every other target) it is pure Go: CGO_ENABLED=0 keeps building.
type terminalPrompter struct {
	// diag prints the prompt lines; injection keeps tests able to script
	// the terminal without one.
	diag func(string)
}

func (p terminalPrompter) Interactive() bool {
	// term.IsTerminal asks the OS console layer directly. A ModeCharDevice
	// check would be wrong on Windows: /dev/null reports as a character
	// device there, and reading a password off NUL would hang the login.
	return term.IsTerminal(int(os.Stdin.Fd()))
}

func (p terminalPrompter) Line(prompt string) (string, error) {
	p.diag(prompt)
	line, err := stdinReader().ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func (p terminalPrompter) Secret(prompt string) (string, error) {
	p.diag(prompt)
	value, err := term.ReadPassword(int(os.Stdin.Fd()))
	// The newline Enter produces is not echoed while echo is off: close the
	// line so the next output starts at its own row.
	p.diag("")
	return string(value), err
}

// stdinReader builds one buffered reader per read: the account prompt and
// the password read happen in this same goroutine, and a shared reader would
// buffer behind x/term's direct fd read. Each Line call starts fresh, so a
// fragment of an aborted read cannot leak into the next one.
func stdinReader() *bufio.Reader { return bufio.NewReader(os.Stdin) }
