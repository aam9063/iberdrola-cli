package model

import "time"

// Granularity is the aggregation level a consumption series was built at
// (docs/ARRANQUE.md 4.2).
type Granularity string

// The three granularities of the contract.
const (
	ByHour  Granularity = "hour"
	ByDay   Granularity = "day"
	ByMonth Granularity = "month"
)

// PointStatus states how the value of a consumption point was obtained
// (P-04): the source, not the model, invents values.
type PointStatus string

// The closed status vocabulary of a consumption point.
const (
	StatusReal      PointStatus = "real"      // measured by the source
	StatusEstimated PointStatus = "estimated" // estimate published by the source
	StatusMissing   PointStatus = "missing"   // no data: never serialised as a zero
)

// Point is one element of a consumption series (docs/ARRANQUE.md 4.2, 6.1).
type Point struct {
	// Start and End bound the half-open interval [Start, End) at the exact
	// offset of each instant. DST change days are series of 23 or 25
	// points: the repeated hour of a 25-hour day appears twice, once with
	// +02:00 and once with +01:00, and is never collapsed
	// (docs/tarifas.md 3).
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`

	// KWH is the consumption of the interval. Nil exactly when Status is
	// missing: a missing hour has no value and is never serialised as zero
	// (P-04).
	KWH *KWH `json:"kwh"`

	// Status says how the value was obtained.
	Status PointStatus `json:"status"`

	// ExportedKWH is the self-consumption energy of the interval, present
	// only when the supply reports it; absent otherwise (P-09 time, exact
	// decimal otherwise).
	ExportedKWH *KWH `json:"exported_kwh,omitempty"`
}

// SupplyRef identifies the supply a payload speaks about. Data payloads
// carry the masked CUPS only: the full code never rides along (P-07).
type SupplyRef struct {
	Alias      string `json:"alias"`
	CUPSMasked string `json:"cups_masked"`
}

// Totals sums a series over the real and estimated points; a missing hour
// contributes nothing (never a zero, P-04).
type Totals struct {
	// KWH is the total consumption of the series.
	KWH KWH `json:"kwh"`
	// ExportedKWH is the total self-consumption energy, present only when
	// the series carries exported points.
	ExportedKWH *KWH `json:"exported_kwh,omitempty"`
}

// Consumption is the payload model of the consumption command
// (docs/ARRANQUE.md 4.2, 6.1). It has no meta of its own: the output
// envelope (internal/output) carries schema_version and meta next to it.
type Consumption struct {
	// Supply identifies the supply.
	Supply SupplyRef `json:"supply"`
	// By is the granularity of the series.
	By Granularity `json:"by"`
	// Points is the series, in chronological order.
	Points []Point `json:"points"`
	// Totals sums the series.
	Totals Totals `json:"totals"`
}
