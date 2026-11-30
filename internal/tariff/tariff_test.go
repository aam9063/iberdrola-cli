package tariff

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/iberdrola-cli/internal/model"
)

// loc is the Europe/Madrid location the tests build real instants with; the
// package embeds the timezone database, so this load never needs the host.
var loc = func() *time.Location {
	l, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		panic(err)
	}
	return l
}()

// at builds an instant from Madrid local clock components.
func at(y int, mo time.Month, d, h, m int) time.Time {
	return time.Date(y, mo, d, h, m, 0, 0, loc)
}

// mustKWH builds a KWH fixture, failing the test on malformed text.
func mustKWH(t *testing.T, text string) model.KWH {
	t.Helper()
	k, err := model.NewKWH(text)
	if err != nil {
		t.Fatalf("NewKWH(%q): %v", text, err)
	}
	return k
}

func requirePeriod(t *testing.T, in time.Time, territory Territory, want Period) {
	t.Helper()

	got, err := PeriodOf(in, territory)
	if err != nil {
		t.Fatalf("PeriodOf(%s, %s): %v", in.Format(time.RFC3339), territory, err)
	}
	if got != want {
		t.Fatalf("PeriodOf(%s, %s) = %s, want %s", in.Format(time.RFC3339), territory, got, want)
	}
}

// TestWorkingDayHourByHour pins the full hour table of Circular 3/2020
// art. 7.3 for an ordinary working day, hour by hour, for both territories.
// These are the same bands the reference cases check through totals; this
// walk is what catches a band misplaced by one hour anywhere.
func TestWorkingDayHourByHour(t *testing.T) {
	for _, tc := range []struct {
		name      string
		territory Territory
		want      []Period // hours 0..23, Wednesday 2026-11-18
	}{
		{
			"peninsula",
			model.TerritoryPeninsula,
			[]Period{
				PeriodValle, PeriodValle, PeriodValle, PeriodValle, PeriodValle, PeriodValle, PeriodValle, PeriodValle,
				PeriodLlano, PeriodLlano, PeriodPunta, PeriodPunta, PeriodPunta, PeriodPunta, PeriodLlano, PeriodLlano,
				PeriodLlano, PeriodLlano, PeriodPunta, PeriodPunta, PeriodPunta, PeriodPunta, PeriodLlano, PeriodLlano,
			},
		},
		{
			"ceuta-melilla",
			model.TerritoryCeutaMelilla,
			[]Period{
				PeriodValle, PeriodValle, PeriodValle, PeriodValle, PeriodValle, PeriodValle, PeriodValle, PeriodValle,
				PeriodLlano, PeriodLlano, PeriodLlano, PeriodPunta, PeriodPunta, PeriodPunta, PeriodPunta, PeriodLlano,
				PeriodLlano, PeriodLlano, PeriodLlano, PeriodPunta, PeriodPunta, PeriodPunta, PeriodPunta, PeriodLlano,
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for h := 0; h < 24; h++ {
				requirePeriod(t, at(2026, time.November, 18, h, 0), tc.territory, tc.want[h])
			}
		})
	}
}

// TestWeekendAndFixedHolidaysAreValleAllDay pins the valle days: every hour
// of a Saturday, a Sunday and each of the nine fixed national holidays is
// valle, in both territories (the table only differs on working days).
func TestWeekendAndFixedHolidaysAreValleAllDay(t *testing.T) {
	days := []time.Time{
		at(2026, time.November, 21, 15, 0), // Saturday
		at(2026, time.November, 22, 15, 0), // Sunday
		at(2026, time.January, 1, 13, 0),   // fixed national holidays
		at(2026, time.January, 6, 13, 0),
		at(2026, time.May, 1, 13, 0),
		at(2026, time.August, 15, 13, 0),
		at(2026, time.October, 12, 13, 0),
		at(2026, time.November, 1, 13, 0),
		at(2026, time.December, 6, 13, 0),
		at(2026, time.December, 8, 13, 0),
		at(2026, time.December, 25, 13, 0),
	}
	for _, in := range days {
		for _, territory := range []Territory{model.TerritoryPeninsula, model.TerritoryCeutaMelilla} {
			requirePeriod(t, in, territory, PeriodValle)
		}
	}
}

// TestDstChangeDaysAreValleAtBothOffsets pins the DST rule the reference
// cases TAR-08 and TAR-09 fix through totals: the change always falls on a
// Sunday, so every real instant of the day is valle without any special case
// in the package, including the repeated hour with its two offsets.
func TestDstChangeDaysAreValleAtBothOffsets(t *testing.T) {
	spring := at(2026, time.March, 29, 0, 0) // 23 hours
	fall := at(2026, time.October, 25, 0, 0) // 25 hours

	springHours, fallHours := 0, 0
	for i := 0; i < 26; i++ {
		if s := spring.Add(time.Duration(i) * time.Hour); s.In(loc).Day() == 29 {
			requirePeriod(t, s, model.TerritoryPeninsula, PeriodValle)
			springHours++
		}
		if f := fall.Add(time.Duration(i) * time.Hour); f.In(loc).Day() == 25 {
			requirePeriod(t, f, model.TerritoryPeninsula, PeriodValle)
			fallHours++
		}
	}
	if springHours != 23 {
		t.Fatalf("spring day: walked %d instants of 2026-03-29, want 23", springHours)
	}
	if fallHours != 25 {
		t.Fatalf("fall day: walked %d instants of 2026-10-25, want 25", fallHours)
	}

	// The repeated hour: two distinct instants, both hours valle.
	first := time.Date(2026, time.October, 25, 2, 0, 0, 0, time.FixedZone("CEST", 2*3600))
	second := time.Date(2026, time.October, 25, 2, 0, 0, 0, time.FixedZone("CET", 3600))
	if first.Equal(second) {
		t.Fatal("the two 02:00 instants of the 25-hour day must differ")
	}
	for _, in := range []time.Time{first, second} {
		requirePeriod(t, in, model.TerritoryPeninsula, PeriodValle)
		requirePeriod(t, in, model.TerritoryCeutaMelilla, PeriodValle)
	}
}

// TestHolidayTableIsInspectableData pins that the holiday set is data the
// caller can inspect, not a scattered if: nine fixed-date national holidays
// (1 and 6 January, 1 May, 15 August, 12 October, 1 November, 6 and 8
// December and 25 December), identical for any year because they are dates
// of fixed calendar position (D-12), and returned as a copy.
func TestHolidayTableIsInspectableData(t *testing.T) {
	for _, year := range []int{2026, 2030, 1900} {
		hs := NationalFixedHolidays(year)
		want := map[string]bool{
			"1 january": true, "6 january": true, "1 may": true, "15 august": true,
			"12 october": true, "1 november": true, "6 december": true, "8 december": true,
			"25 december": true,
		}
		if len(hs) != len(want) {
			t.Fatalf("year %d: %d fixed national holidays, want %d: %+v", year, len(hs), len(want), hs)
		}
		for _, h := range hs {
			key := fmt.Sprintf("%d %s", h.Day, strings.ToLower(h.Month.String()))
			if !want[key] {
				t.Fatalf("year %d: unexpected holiday %q (%s %d)", year, h.Name, h.Month, h.Day)
			}
			delete(want, key)
		}
		if n := len(want); n != 0 {
			t.Fatalf("year %d: %d expected holidays never seen", year, n)
		}
	}

	// The returned slice is a copy: editing it must not change the table.
	hs := NationalFixedHolidays(2026)
	hs[0] = NationalFixedHoliday{Name: "tampered", Month: time.February, Day: 30}
	if again := NationalFixedHolidays(2026); again[0].Name == "tampered" {
		t.Fatal("NationalFixedHolidays handed out the table itself")
	}
}

// TestD12MovableHolidayIsAWorkingDay pins D-12 verbatim: Good Friday has no
// fixed date, the art. 7.3 exclusion ("los que no tienen fecha fija") reaches
// it, and it is an ordinary working day with the normal punta/llano/valle
// split. Easter Sunday 2026 is 5 April, so Good Friday is 3 April; in 2027 it
// is 26 March. Both are Fridays; the test proves it against the real
// calendar rather than trusting it.
func TestD12MovableHolidayIsAWorkingDay(t *testing.T) {
	for _, d := range []struct {
		y   int
		m   time.Month
		day int
	}{
		{2026, time.April, 3},
		{2027, time.March, 26},
	} {
		in := at(d.y, d.m, d.day, 12, 0)
		if got := in.Weekday(); got != time.Friday {
			t.Fatalf("%s: expected a Friday fixture, got %s", in.Format("2006-01-02"), got)
		}
		name := in.Format("2006-01-02")
		t.Run(name, func(t *testing.T) {
			peninsula := model.TerritoryPeninsula
			requirePeriod(t, at(d.y, d.m, d.day, 10, 0), peninsula, PeriodPunta)
			requirePeriod(t, at(d.y, d.m, d.day, 12, 0), peninsula, PeriodPunta)
			requirePeriod(t, at(d.y, d.m, d.day, 15, 0), peninsula, PeriodLlano)
			requirePeriod(t, at(d.y, d.m, d.day, 4, 0), peninsula, PeriodValle)

			ceuta := model.TerritoryCeutaMelilla
			requirePeriod(t, at(d.y, d.m, d.day, 11, 0), ceuta, PeriodPunta)
			requirePeriod(t, at(d.y, d.m, d.day, 15, 0), ceuta, PeriodLlano)
		})
	}
}

// TestD12TransferredHolidayIsAWorkingDay pins the second half of D-12: when a
// fixed holiday falls on a Sunday the official calendar transfers the
// celebration to another day (7 December 2026 replaces 6 December); the
// transferred date is a substitute, not a fixed-date holiday, so it is a
// working day. The fixed neighbours keep their own rule: 6 December 2026 is
// valle because it is a Sunday, 8 December 2026 because it is a fixed-date
// national holiday; neither contagion reaches the Monday between them.
func TestD12TransferredHolidayIsAWorkingDay(t *testing.T) {
	if got := at(2026, time.December, 7, 0, 0).Weekday(); got != time.Monday {
		t.Fatalf("expected a Monday fixture, got %s", got)
	}
	peninsula := model.TerritoryPeninsula
	requirePeriod(t, at(2026, time.December, 7, 12, 0), peninsula, PeriodPunta) // working day
	requirePeriod(t, at(2026, time.December, 7, 4, 0), peninsula, PeriodValle)  // still 0-8 valle
	requirePeriod(t, at(2026, time.December, 6, 12, 0), peninsula, PeriodValle) // Sunday
	requirePeriod(t, at(2026, time.December, 8, 12, 0), peninsula, PeriodValle) // fixed holiday
}

// TestUnknownTerritoryIsRejected pins D-13's "no se infiere": a territory
// value outside the two tables is an error, never a guess.
func TestUnknownTerritoryIsRejected(t *testing.T) {
	for _, territory := range []Territory{"", "peninsula", "portugal", "PENINSULA-BALears-CANARIAS"} {
		t.Run(string(territory), func(t *testing.T) {
			if _, err := PeriodOf(at(2026, time.November, 18, 12, 0), territory); err == nil {
				t.Fatal("PeriodOf accepted an unknown territory")
			}
			pts := []Point{{At: at(2026, time.November, 18, 12, 0), KWH: mustKWH(t, "1.000")}}
			if _, err := Split(pts, territory); err == nil {
				t.Fatal("Split accepted an unknown territory")
			}
		})
	}
}

// TestUnalignedHourIsRejected pins that a point must be an exact local
// clock hour. Fractional instants are data errors the caller must not
// paper over; note that the skipped hour of the spring change day exists
// as no instant at all (every nanosecond of 01:00-02:00 UTC that day maps
// to a real local hour), so only fractional instants can be misaligned.
func TestUnalignedHourIsRejected(t *testing.T) {
	bad := []time.Time{
		at(2026, time.November, 18, 10, 30), // half past, plain working day
		at(2026, time.November, 18, 12, 0).Add(42 * time.Second),
		at(2026, time.March, 29, 3, 30), // half past on the 23-hour day
	}
	for _, in := range bad {
		if _, err := PeriodOf(in, model.TerritoryPeninsula); err == nil {
			t.Fatalf("PeriodOf(%s) accepted a non-hour instant", in.Format(time.RFC3339))
		}
	}
}

// TestDuplicatePointsAreRejected pins that the same instant twice would
// double-count kWh: Split refuses instead of summing it silently.
func TestDuplicatePointsAreRejected(t *testing.T) {
	in := at(2026, time.November, 18, 10, 0)
	pts := []Point{
		{At: in, KWH: mustKWH(t, "1.000")},
		{At: in.UTC(), KWH: mustKWH(t, "5.000")},
	}
	summary, err := Split(pts, model.TerritoryPeninsula)
	if err == nil {
		t.Fatalf("Split accepted a duplicate instant: %+v", summary)
	}
}

// TestZeroValueTotals pins the empty set shape: every period present at
// exactly 0.000, hours zero, total zero — no nil map, no decimal zero value
// escaping the scale.
func TestZeroValueTotals(t *testing.T) {
	summary, err := Split(nil, model.TerritoryPeninsula)
	if err != nil {
		t.Fatalf("Split(nil): %v", err)
	}
	for _, name := range []struct {
		label string
		got   string
	}{
		{"punta", summary.Totals.Punta.StringFixed(3)},
		{"llano", summary.Totals.Llano.StringFixed(3)},
		{"valle", summary.Totals.Valle.StringFixed(3)},
		{"total", summary.Totals.Total.StringFixed(3)},
	} {
		if name.got != "0.000" {
			t.Fatalf("empty split: totals %s = %s, want 0.000", name.label, name.got)
		}
	}
	for _, period := range []Period{PeriodPunta, PeriodLlano, PeriodValle} {
		if got := summary.Totals.Hours[period]; got != 0 {
			t.Fatalf("empty split: hours %s = %d, want 0", period, got)
		}
	}
	if got := len(summary.Totals.Hours); got != 3 {
		t.Fatalf("empty split: hours map has %d keys, want 3", got)
	}
	if got := len(summary.PerPoint); got != 0 {
		t.Fatalf("empty split: %d per-point entries, want 0", got)
	}
}

// TestZoneEquivalence pins that the classification depends only on the
// instant, not on the zone the caller happened to carry: a point built in
// Madrid local time and its UTC copy land in the same period.
func TestZoneEquivalence(t *testing.T) {
	local := at(2026, time.November, 18, 14, 0)
	want, err := PeriodOf(local, model.TerritoryPeninsula)
	if err != nil {
		t.Fatalf("PeriodOf(local): %v", err)
	}
	got, err := PeriodOf(local.UTC(), model.TerritoryPeninsula)
	if err != nil {
		t.Fatalf("PeriodOf(utc): %v", err)
	}
	if got != want {
		t.Fatalf("same instant in two zones split differently: %s vs %s", got, want)
	}
}

// TestMissingHoursContributeNothing pins two things at once: exactly
// additive decimals (P-09) and that hours without data are simply not there
// — they neither count as hours nor contribute zero (P-04).
func TestMissingHoursContributeNothing(t *testing.T) {
	peninsula := model.TerritoryPeninsula
	pts := []Point{
		{At: at(2026, time.November, 18, 10, 0), KWH: mustKWH(t, "0.150")},
		{At: at(2026, time.November, 18, 15, 0), KWH: mustKWH(t, "0.250")},
		{At: at(2026, time.November, 18, 22, 0), KWH: mustKWH(t, "0.100")},
	}
	summary, err := Split(pts, peninsula)
	if err != nil {
		t.Fatalf("Split: %v", err)
	}
	check := func(label, got, want string) {
		if got != want {
			t.Fatalf("%s = %s, want %s", label, got, want)
		}
	}
	check("punta", summary.Totals.Punta.StringFixed(3), "0.150")
	check("llano", summary.Totals.Llano.StringFixed(3), "0.350")
	check("valle", summary.Totals.Valle.StringFixed(3), "0.000")
	check("total", summary.Totals.Total.StringFixed(3), "0.500")
	check("hours punta", fmt.Sprint(summary.Totals.Hours[PeriodPunta]), "1")
	check("hours llano", fmt.Sprint(summary.Totals.Hours[PeriodLlano]), "2")
	check("hours valle", fmt.Sprint(summary.Totals.Hours[PeriodValle]), "0")
	// 22:00 sits in the 22-24 llano band but 20:00 and 21:00 are punta:
	// Only three of the 24 hours carry data: the other 21 are missing hours,
	// never zeros.
	check("per-point periods", func() string {
		parts := make([]string, 0, len(summary.PerPoint))
		for _, ps := range summary.PerPoint {
			parts = append(parts, string(ps.Period))
		}
		return strings.Join(parts, ",")
	}(), "punta,llano,llano")
}
