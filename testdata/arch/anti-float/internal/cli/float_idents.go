//go:build ignore

// BAD EXAMPLE, file 1 of 2, for the anti-float rule (AGENTS.md 5.1):
// float64 and float32 identifiers in the render path. Energy and money are
// exact decimal (shopspring/decimal); a single float slips rounding into the
// one output an agent keys on.
package cli

// floatsBreakTheRule declares the exact float types the rule forbids.
func floatsBreakTheRule() (float64, float32) {
	return 0, 0
}
