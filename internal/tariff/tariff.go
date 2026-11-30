// Package tariff splits hourly electricity consumption into the three
// energy periods of the 2.0TD tariff — punta, llano and valle — exactly as
// Circular 3/2020, art. 7.3, of the CNMC defines them (docs/tarifas.md). The
// package is pure: it imports neither network nor clock code and never calls
// time.Now; every classification is a function of the instants the caller
// passes, and energy is summed as exact model.KWH decimals (P-09).
//
// Hour tables (local clock hours of Europe/Madrid, Monday to Friday working
// days):
//
//	peninsula-balears-canarias: punta 10-14 and 18-22, llano 8-10, 14-18
//	and 22-24, valle 0-8.
//	ceuta-melilla: punta 11-15 and 19-23, llano 8-11, 15-19 and 23-24,
//	valle 0-8.
//
// Every hour of Saturday and Sunday, of 6 January and of the fixed-date
// national holidays of the official calendar (docs/tarifas.md 2) is valle.
// Movable holidays and transferred dates are working days: D-12 reads the
// art. 7.3 exclusion ("los festivos sustituibles y los que no tienen fecha
// fija") literally. The two DST change days always fall on a Sunday, so
// their 23 or 25 hours are all valle and only the hour count varies.
package tariff

import (
	"fmt"
	"time"

	"github.com/aam9063/iberdrola-cli/internal/model"
	"github.com/shopspring/decimal"
)

// Territory is model.Territory, the supply field D-13 added (Circular
// 3/2020 art. 7.3): the Circular only defines two tables,
// peninsula-balears-canarias and ceuta-melilla, and the value is never
// inferred. The package consumes the model type instead of a second one,
// so internal/app hands the supply's territory over by identity, not by
// mapping.
type Territory = model.Territory

// Period is one of the three energy periods of the 2.0TD tariff (Circular
// 3/2020, art. 7.3). The power term of the same tariff keeps its own two
// periods (art. 7.4); this package does not do power.
type Period string

const (
	// PeriodPunta is the peak period.
	PeriodPunta Period = "punta"
	// PeriodLlano is the flat period.
	PeriodLlano Period = "llano"
	// PeriodValle is the valley period.
	PeriodValle Period = "valle"
)

// String returns the name of the period as the contract and the sources
// spell it.
func (p Period) String() string { return string(p) }

// band is one local-clock interval [from, to) of a working day.
type band struct {
	period Period
	from   int
	to     int
}

// peninsulaBands and ceutaMelillaBands list the punta and llano bands of
// each territory's working day. Every hour outside them is valle (00-08),
// so the valle band needs no entry.
var (
	peninsulaBands = []band{
		{PeriodPunta, 10, 14},
		{PeriodPunta, 18, 22},
		{PeriodLlano, 8, 10},
		{PeriodLlano, 14, 18},
		{PeriodLlano, 22, 24},
	}

	ceutaMelillaBands = []band{
		{PeriodPunta, 11, 15},
		{PeriodPunta, 19, 23},
		{PeriodLlano, 8, 11},
		{PeriodLlano, 15, 19},
		{PeriodLlano, 23, 24},
	}
)

// bandsOf returns the punta and llano bands of a working day for the
// territory; a rejected territory returns nil and is refused upstream.
func bandsOf(t Territory) []band {
	switch t {
	case model.TerritoryPeninsula:
		return peninsulaBands
	case model.TerritoryCeutaMelilla:
		return ceutaMelillaBands
	}
	return nil
}

// periodOfLocal classifies one Madrid local clock hour against a
// territory's table.
func periodOfLocal(in time.Time, territory Territory) Period {
	if in.Weekday() == time.Saturday || in.Weekday() == time.Sunday {
		return PeriodValle
	}
	if isFixedNationalHoliday(in.Month(), in.Day()) {
		return PeriodValle
	}
	for _, b := range bandsOf(territory) {
		if in.Hour() >= b.from && in.Hour() < b.to {
			return b.period
		}
	}
	return PeriodValle
}

// Point is one hourly consumption value at a real instant.
type Point struct {
	// At is the instant of the reading, carrying the offset the source
	// reported. The package classifies it by the Europe/Madrid local clock
	// of this instant (docs/tarifas.md 3), so the skipped hour of a 23-hour
	// day and both instants of a repeated hour are caller-visible facts.
	At time.Time

	// KWH is the energy consumed in the hour. A missing hour (P-04) is
	// simply not passed: it contributes neither energy nor an hour to any
	// count.
	KWH model.KWH
}

// PointSplit is one point with the period this package assigned it.
type PointSplit struct {
	At     time.Time
	KWH    model.KWH
	Period Period
}

// Totals sums a set of points over the three energy periods.
type Totals struct {
	// Punta, Llano and Valle carry the exact energy of each period.
	Punta model.KWH
	Llano model.KWH
	Valle model.KWH

	// Total is the sum of the three periods.
	Total model.KWH

	// Hours counts, per period, the points that carried data: hours
	// without data are absent, never zeros (P-04).
	Hours map[Period]int
}

// Summary is the result of splitting a set of points: every point with its
// period, in input order, and the totals per period.
type Summary struct {
	PerPoint []PointSplit
	Totals   Totals
}

// PeriodOf reports which energy period the exact local clock hour holding
// the instant belongs to, under the territory's hour table. The instant
// must be an exact Europe/Madrid local clock hour, which is what hourly
// consumption data is, and must carry its real offset. The package never
// reads a clock: callers pass the instants (docs/ARRANQUE.md 8.2).
func PeriodOf(instant time.Time, territory Territory) (Period, error) {
	terr, err := checkTerritory(territory)
	if err != nil {
		return "", err
	}
	in, err := madridHour(instant)
	if err != nil {
		return "", err
	}
	return periodOfLocal(in, terr), nil
}

// Split classifies every point under the territory's table and totals the
// energy per period. Points may span any set of days and any order; the
// same instant twice, an unknown territory or a non-hour instant are
// refused, never silently folded into plausible totals.
func Split(points []Point, territory Territory) (Summary, error) {
	terr, err := checkTerritory(territory)
	if err != nil {
		return Summary{}, err
	}

	summary := Summary{
		Totals: Totals{
			Punta: zeroKWH(),
			Llano: zeroKWH(),
			Valle: zeroKWH(),
			Total: zeroKWH(),
			Hours: map[Period]int{PeriodPunta: 0, PeriodLlano: 0, PeriodValle: 0},
		},
		PerPoint: make([]PointSplit, 0, len(points)),
	}
	seen := make(map[int64]bool, len(points))
	for _, p := range points {
		period, err := PeriodOf(p.At, terr)
		if err != nil {
			return Summary{}, err
		}
		if seen[p.At.Unix()] {
			return Summary{}, fmt.Errorf("duplicate consumption point at %s: a repeated instant would count its kWh twice", p.At.Format(time.RFC3339))
		}
		seen[p.At.Unix()] = true

		summary.PerPoint = append(summary.PerPoint, PointSplit{At: p.At, KWH: p.KWH, Period: period})
		summary.Totals.Hours[period]++
		switch period {
		case PeriodPunta:
			summary.Totals.Punta = model.KWH{Decimal: summary.Totals.Punta.Add(p.KWH.Decimal)}
		case PeriodLlano:
			summary.Totals.Llano = model.KWH{Decimal: summary.Totals.Llano.Add(p.KWH.Decimal)}
		case PeriodValle:
			summary.Totals.Valle = model.KWH{Decimal: summary.Totals.Valle.Add(p.KWH.Decimal)}
		}
	}
	summary.Totals.Total = model.KWH{
		Decimal: summary.Totals.Punta.Add(summary.Totals.Llano.Decimal).Add(summary.Totals.Valle.Decimal),
	}
	return summary, nil
}

// checkTerritory pins D-13: the territory is never inferred, so a value
// outside the two tables is refused loudly.
func checkTerritory(territory Territory) (Territory, error) {
	if !territory.IsKnown() {
		return "", fmt.Errorf("unknown territory %q: expected %q or %q (Circular 3/2020 art. 7.3 has two tables, docs/tarifas.md 6)", string(territory), model.TerritoryPeninsula, model.TerritoryCeutaMelilla)
	}
	return territory, nil
}

// madridHour validates that the instant is an exact Europe/Madrid local
// clock hour and returns the instant in that location.
func madridHour(instant time.Time) (time.Time, error) {
	if instant.IsZero() {
		return time.Time{}, fmt.Errorf("instant is zero: a consumption point carries a real instant with its offset")
	}
	loc, err := madridLocation()
	if err != nil {
		return time.Time{}, err
	}
	in := instant.In(loc)
	if in.Minute() != 0 || in.Second() != 0 || in.Nanosecond() != 0 {
		return time.Time{}, fmt.Errorf("instant %s is not aligned to the local clock hour of %s", instant.Format(time.RFC3339), in.Format("2006-01-02"))
	}
	return in, nil
}

// zeroKWH seeds the accumulators so that an empty set reports exactly
// "0.000" instead of leaning on the zero value of the decimal type.
func zeroKWH() model.KWH {
	return model.KWH{Decimal: decimal.NewFromInt(0)}
}
