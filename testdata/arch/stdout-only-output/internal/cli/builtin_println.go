//go:build ignore

// BAD EXAMPLE, file 2 of 3, for the stdout-only-output rule: the builtin
// println writes straight to stderr without importing anything, which is
// why this rule checks calls and not only imports.
package cli

// rawPrintBreaksTheRule writes a process stream via the builtin println.
func rawPrintBreaksTheRule() {
	println("iberdrola: synthetic note on stderr") //nolint:forbidigo // the violation itself
}
