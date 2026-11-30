//go:build ignore

// LEGITIMATE counterpart inside the same fixture tree: the model passing a
// time value handed to it, instead of reading a clock, must produce no
// finding.
package model

import "time"

// ValidHours uses the instants its caller provides; the model stays pure.
func ValidHours(from, to time.Time) time.Duration {
	return to.Sub(from)
}
