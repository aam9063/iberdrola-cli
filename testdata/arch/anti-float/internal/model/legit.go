//go:build ignore

// LEGITIMATE counterpart inside the same fixture tree: the model built on
// exact decimal (shopspring/decimal) and integer counts must produce no
// anti-float finding.
package model

import "github.com/shopspring/decimal"

// KWh is an exact energy value; no float ever enters the model.
type KWh struct {
	value decimal.Decimal
}

// Cents is money as integer minor units, exact by construction.
type Cents int64
