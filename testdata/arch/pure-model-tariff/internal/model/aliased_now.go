//go:build ignore

// BAD EXAMPLE, second file for pure-model-tariff: an ALIASED time import.
// The checker resolves selector names through the import table, so a clock
// hiding behind an alias must still be rejected — this proves the rule is
// not a naive string match on "time.Now".
package model

import tw "time"

// aliasedNowBreaksTheRule is exactly as illegal as time.Now.
func aliasedNowBreaksTheRule() tw.Time {
	return tw.Now() // aliased clock, same violation
}
