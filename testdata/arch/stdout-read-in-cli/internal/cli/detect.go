//go:build ignore

// LEGITIMATE counterpart for the stdout-only-output rule: reading stdout-ness
// inside a presentation package is NOT a write. This mirrors how
// internal/cli/palette.go detects a terminal: it passes os.Stdout to a
// function local to the same package, which only reads its metadata. It must
// produce no finding.
package cli

import "os"

// wantsColor reports whether the stream can take colour codes.
func wantsColor(stdout *os.File) bool {
	info, err := stdout.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func detect() bool {
	return wantsColor(os.Stdout)
}
