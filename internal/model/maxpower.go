package model

import "time"

// MaxPower is the payload model of the max-power command
// (docs/ARRANQUE.md 4.3): one entry per affected period, each carrying the
// comparison figures contracted_kw and ratio as facts (P-10), never a
// recommendation. It has no meta of its own: the output envelope
// (internal/output) carries schema_version and meta next to it.
type MaxPower struct {
	// Supply identifies the supply.
	Supply SupplyRef `json:"supply"`
	// Year is the year the maxima were read for.
	Year int `json:"year"`
	// Maxima carries one entry per month and period with a maximum reported by
	// the source (ARRANQUE 4.3): the same period repeats across months.
	Maxima []MaxPowerPoint `json:"maxima"`
}

// MaxPowerPoint is the maximum demand of one tariff period over the
// consulted scope.
type MaxPowerPoint struct {
	// Period is the tariff period (P1, P2...).
	Period string `json:"period"`
	// Timestamp is the instant of the maximum demand, at the exact offset
	// of the hour.
	Timestamp time.Time `json:"timestamp"`
	// KW is the maximum demand, exactly as the source reported it.
	KW PowerKW `json:"kw"`

	// ContractedKW is the contracted power of the same period, for
	// comparison. Nil when the source did not say: null in JSON, never
	// invented (P-10).
	ContractedKW *PowerKW `json:"contracted_kw"`
	// Ratio is kw / contracted_kw as a rounded figure — a fact for
	// comparison, never a recommendation. Nil exactly when ContractedKW is
	// nil (see docs/adr/0005-contrato-json.md).
	Ratio *Ratio `json:"ratio"`
}
