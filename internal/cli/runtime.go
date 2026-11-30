package cli

import (
	"errors"
	"io"
	"os"
	"strings"

	"github.com/aam9063/iberdrola-cli/internal/output"
	"golang.org/x/term"
)

// runContext is the seam every command receives: the credential store, the
// prompter for interactive input and the two process streams. Production
// wires the real keyring-backed store and the terminal prompter; tests
// inject fakes, so no test reaches a real keychain or requires a terminal
// (AGENTS.md 5.1, docs/ARRANQUE.md §9).
//
// Stream discipline (RuleStdoutOnlyOutput of internal/arch): os.Stdout and
// os.Stderr appear ONLY as arguments of internal/output calls — every write,
// including every error envelope of §6.3, flows through internal/output,
// which owns the exit-code contract. In tests rt.out/rt.errW point at the
// test's own buffers, and os.Stdout/os.Stderr are never touched.
type runContext struct {
	out      io.Writer
	errW     io.Writer
	store    credentialStore
	prompter promptIO

	// palette carries the colour decision (NO_COLOR, TERM=dumb, --no-color,
	// and whether stdout is a terminal); nil is replaced at construction
	// with PaletteFromEnv().
	palette *Palette

	// utf8 chooses the alphabet of the legible render; false flattens
	// accents and glyphs for terminals without UTF-8.
	utf8 bool

	// width is the measured render width (40..140); 0 means "measure the
	// terminal, fall back to 100 when stdout is not a terminal".
	width int
}

// newRunContext builds the production runtime: the real terminal prompter
// and the environment's colour and alphabet decisions.
func newRunContext() *runContext {
	rt := &runContext{
		store:   keyringStore{},
		palette: PaletteFromEnv(),
		utf8:    utf8FromEnv(),
		width:   measuredWidth(os.Stdout),
	}
	rt.prompter = newPrompter(rt)
	return rt
}

// writeStdout writes verbatim legible text through internal/output (P-01):
// nil stream means the process stdout.
func (rt *runContext) writeStdout(s string) {
	if rt.out != nil {
		_ = output.Plain(rt.out, s)
		return
	}
	_ = output.Plain(os.Stdout, s)
}

// writeStderr writes a diagnostic line through internal/output.
func (rt *runContext) writeStderr(s string) {
	if rt.errW != nil {
		_ = output.Plain(rt.errW, s)
		return
	}
	_ = output.Plain(os.Stderr, s)
}

// reportError writes the §6.3 error envelope to stderr, exactly once. The
// envelope is the only error surface: stdout stays data-only (P-01).
func (rt *runContext) reportError(err error) error {
	if rt.errW != nil {
		return output.WriteError(rt.errW, err)
	}
	return output.WriteError(os.Stderr, err)
}

// renderWidth returns the width the legible render lays out at: the measured
// terminal width clamped to the test range of ARRANQUE 5.2 (40..140), or
// 100 when stdout is not a terminal (piped output, agents).
func (rt *runContext) renderWidth() int {
	if rt.width >= 40 {
		return min(rt.width, 140)
	}
	return 40
}

// defaultRenderWidth is the piped-output width: wide enough for the tables
// and equal to the width the goldens pin.
const defaultRenderWidth = 100

// measuredWidth reads the terminal width of stdout. It is a READ of the
// stream (isTerminal and Fd do not write): the arch rule classifies it as a
// read, like the palette's terminal detection.
func measuredWidth(stdout *os.File) int {
	if !isTerminal(stdout) {
		return defaultRenderWidth
	}
	w, _, err := term.GetSize(int(stdout.Fd()))
	if err != nil || w <= 0 {
		return defaultRenderWidth
	}
	return w
}

// utf8FromEnv guesses the alphabet from the locale environment: an explicit
// locale without UTF-8 (LANG=C, lc_ctype iso-8859-1) means ASCII; nothing at
// all (the common Windows case) means UTF-8, which modern terminals speak.
func utf8FromEnv() bool {
	for _, key := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		v := os.Getenv(key)
		if v == "" {
			continue
		}
		lower := strings.ToLower(v)
		return strings.Contains(lower, "utf-8") || strings.Contains(lower, "utf8")
	}
	return true
}

// Execute runs the command tree with the production runtime and translates
// every error into the §6.3 envelope and exit code. It is cmd/iberdrola's
// whole job.
func Execute(args []string) int {
	rt := newRunContext()
	return rt.run(args)
}

// executeRoot runs a custom runtime (tests inject fakes here) with the
// production translation and reporting identical to Execute.
func executeRoot(rt *runContext, args []string) int {
	return rt.run(args)
}

// run executes the tree and maps the result to the process exit code: the
// typed errors of §6.3 carry their own code; an unexpected error is internal
// (1), never an invented code. On error the envelope goes to stderr exactly
// once; on success nothing but the command's own output is written.
func (rt *runContext) run(args []string) int {
	root := newRootCommand(rt)
	root.SetArgs(args) // never read os.Args twice: the tree executes ONLY these
	_, err := root.ExecuteC()
	if err != nil {
		if typed := asUsageError(err); typed != nil {
			err = typed
		}
		_ = rt.reportError(err)
		return int(output.ExitCodeFor(err))
	}
	return int(output.ExitSuccess)
}

// asUsageError wraps any cobra/pflag error (an unknown flag, an unknown
// command, a flag without its argument) as a usage error of §6.3: a CLI
// mistake is a user error, exit 2. The detail travels inside the message so
// nothing from cobra is lost, silently replaced or re-keyed.
// asUsageError wraps any cobra/pflag error (an unknown flag, an unknown
// command, a flag without its argument) as a usage error of the 6.3
// taxonomy: a CLI mistake is a user error, exit 2. The detail travels
// inside the message so nothing from cobra is lost. A typed error built by
// a command passes untouched.
func asUsageError(err error) *output.Error {
	var typed *output.Error
	if errors.As(err, &typed) {
		return nil
	}
	return output.NewError(output.TypeUsage, "Uso inválido: "+err.Error())
}
