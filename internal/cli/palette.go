package cli

import "os"

// Palette says whether the render may use colour at all. It is deliberately
// NOT lipgloss: SGR codes are written literally so the golden fixtures stay
// byte-stable on every platform and CI job, while the rules are the same.
// The palette is the project's own: bold cyan for headings, magenta for the
// bars, dim for the provenance lines and per-status hues; nothing borrowed
// from the corporate identity of any source (ARRANQUE 2.6).
type Palette struct {
	// Color switches all paint methods to their plain-text form when false.
	Color bool
}

// PaletteFromEnv reads the colour environment the way the contract wants
// (ARRANQUE 5.2): NO_COLOR (any non-empty value) and TERM=dumb turn colour
// off. The --no-color flag of a command calls DisableColor on the palette
// this returns.
func PaletteFromEnv() *Palette {
	return &Palette{Color: colorWanted(os.Stdout)}
}

// isTerminal is the stdout-detection seam. Tests replace it because a test
// binary's stdout is always a pipe, which would make every palette assertion
// environment-dependent.
var isTerminal = func(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// colorWanted decides whether the render may paint: the user has not asked for
// plain text, the terminal is not dumb, and stdout is a terminal. The last
// condition matters as much as the others — piping the output into a file, a
// pager or an agent that captures stdout must never carry SGR codes.
func colorWanted(stdout *os.File) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	return stdout != nil && isTerminal(stdout)
}

// DisableColor forces the plain-text form (--no-color).
func (p *Palette) DisableColor() { p.Color = false }

// SGR wrapping is plain ANSI so tests and goldens can pin exact bytes.
const sgrReset = "\x1b[0m"

func (p Palette) paint(code, s string) string {
	if !p.Color {
		return s
	}
	return "\x1b[" + code + "m" + s + sgrReset
}

// Heading paints a section heading (bold cyan).
func (p Palette) Heading(s string) string { return p.paint("1;36", s) }

// Accent paints the text bars (magenta).
func (p Palette) Accent(s string) string { return p.paint("35", s) }

// Muted paints the provenance and auxiliary lines (dim).
func (p Palette) Muted(s string) string { return p.paint("90", s) }

// Real paints a real-data status cell (bold blue).
func (p Palette) Real(s string) string { return p.paint("1;34", s) }

// Estimated paints an estimated-data status cell (yellow).
func (p Palette) Estimated(s string) string { return p.paint("33", s) }

// Missing paints a missing-data status cell (dim).
func (p Palette) Missing(s string) string { return p.paint("90", s) }
