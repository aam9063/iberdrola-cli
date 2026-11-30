// Package model is the normalised data contract of docs/ARRANQUE.md 4.1-4.3:
// the shapes every presentation layer (CLI --json, MCP tool, TUI view) reads
// through internal/app. Its tests prove that the schemas under schemas/
// validate what these types emit, byte for byte, against committed goldens
// (testdata/model/).
//
// Personal-data discipline: the contract carries no address and no contract
// holder — they are not part of the model (docs/ARRANQUE.md 4.1) and parsers
// must drop them before normalisation (P-07). The full CUPS lives in its own
// field that stays empty unless a caller sets it deliberately
// (--show-cups); the masked CUPS is always present.
//
// Decimal discipline (P-09): energy and power are exact shopspring/decimal
// values serialised as JSON strings; binary floating point is banned here. Timestamps keep the
// source's exact instant, including the offset of the hour, so the repeated
// hour of a DST change day is serialised twice, once per offset
// (docs/tarifas.md 3).
//
// The model carries no meta and no schema_version of its own: those belong
// to the output envelope (internal/output, docs/ARRANQUE.md 6.1), and the
// published schemas pin them as consts.
package model

// Supply is one supply point exactly as the sources normalised it
// (docs/ARRANQUE.md 4.1). Address and holder are consciously absent: they
// never leave the source (P-07).
type Supply struct {
	// Alias is the user's local name for the supply (casa).
	Alias string `json:"alias"`

	// CUPSMasked is always present: personal data out of the source leaves
	// only in masked form (P-07).
	CUPSMasked string `json:"cups_masked"`

	// CUPS is the full 20+3 character code, a field deliberately separate
	// from CUPSMasked so it is never populated by default: callers fill it
	// only to honour an explicit --show-cups request. It is omitted from
	// the JSON while empty.
	CUPS string `json:"cups,omitempty"`

	// Distributor names the distributor, with its code, as the source
	// reported it.
	Distributor string `json:"distributor"`

	// Tariff is the contracted tariff code (2.0TD, 3.0TD...). Nil when the
	// source did not say: null in JSON, never inferred.
	Tariff *string `json:"tariff"`

	// ContractedPowerKW carries one entry per tariff period as reported.
	// Producers serialise it never as null: an empty list means the source
	// did not say, which the schema represents as [].
	ContractedPowerKW []PeriodPower `json:"contracted_power_kw"`

	// Sources lists where this supply has been seen. Producers never leave
	// it nil; the schema requires at least one source.
	Sources []string `json:"sources"`

	// Territory decides which clock-hour table the tariff split uses
	// (ARRANQUE 4.6, D-13): the Circular 3/2020 gives Ceuta and Melilla a
	// different punta/llano/valle table from the rest of Spain. It is
	// required, because a split with the wrong table is silently wrong.
	Territory Territory `json:"territory"`
}

// PeriodPower is one contracted-power entry for one tariff period.
type PeriodPower struct {
	// Period is the tariff period (P1, P2...). The number of periods
	// depends on the tariff: two on 2.0TD, up to six on 6.xTD.
	Period string `json:"period"`
	// KW is the contracted power of the period, exact (P-09).
	KW PowerKW `json:"kw"`
}

// Territory is where the supply sits, which decides the punta/llano/valle
// table (Circular 3/2020 art. 7.3). Only two tables exist, so only two
// values: anything else would be an invented third.
type Territory string

const (
	// TerritoryPeninsula covers the Peninsula, Illes Balears and Canarias:
	// punta 10-14 and 18-22, llano 8-10, 14-18 and 22-24, valle 0-8.
	TerritoryPeninsula Territory = "peninsula-balears-canarias"
	// TerritoryCeutaMelilla covers Ceuta and Melilla: punta 11-15 and 19-23,
	// llano 8-11, 15-19 and 23-24, valle 0-8. Same table for both cities.
	TerritoryCeutaMelilla Territory = "ceuta-melilla"
)

// IsKnown reports whether t is one of the two tables the Circular defines.
func (t Territory) IsKnown() bool {
	return t == TerritoryPeninsula || t == TerritoryCeutaMelilla
}
