//go:build ignore

// BAD EXAMPLE, file 2 of 2, for the anti-float rule: a strconv.ParseFloat
// call in the render path, rejected together with the float identifiers
// (the float64 this returns is discarded on purpose: _ swallows it, leaving
// the ParseFloat call as the only violating construct of this file).
package cli

import "strconv"

// parseBreaksTheRule turns the source's decimal string into a float, the
// exact rounding 5.1 forbids; decimal.NewFromString is the only legal way.
func parseBreaksTheRule(s string) error {
	_, err := strconv.ParseFloat(s, 64) //nolint:gosec // the violation itself
	return err
}
