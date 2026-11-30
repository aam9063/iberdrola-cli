package tariff

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/iberdrola-cli/internal/model"
)

// The ten reference cases under testdata/tariff/ are hand-calculated and are
// the hard contract of this package. This harness feeds each case's hourly
// consumption through the real public API (Split) and compares the totals
// against the hand-written expectations. It never edits a case.
//
// Instant provenance (docs/tarifas.md 3): the instants are derived from the
// case date with the real Europe/Madrid calendar, never invented:
//   - cases with a `hours` map use one exact local clock hour per label;
//   - cases without one (the DST placeholders TAR-08 and TAR-09) use the
//     hours_in_day count and a flat 1.000 kWh per hour, which is enough to
//     pin their hand-written expectations (23 or 25 hours, all valle).
// The offsets come out of the timezone database, the same source the package
// itself loads, so no test invents an offset.

type referenceCase struct {
	ID           string            `json:"id"`
	Description  string            `json:"description"`
	Date         string            `json:"date"`
	Weekday      string            `json:"weekday"`
	Territory    string            `json:"territory"`
	Timezone     string            `json:"timezone"`
	HoursInDay   int               `json:"hours_in_day"`
	KWHEveryHour string            `json:"kwh_every_hour"`
	Hours        map[string]string `json:"hours"`
	Expected     struct {
		Hours map[string]int    `json:"hours"`
		KWH   map[string]string `json:"kwh"`
	} `json:"expected"`
}

// periodIndex maps a period onto a fixed slot for local counting.
func periodIndex(p Period) int {
	switch p {
	case PeriodPunta:
		return 0
	case PeriodLlano:
		return 1
	case PeriodValle:
		return 2
	}
	return -1
}

// fixtureTerritory maps the fixture shorthand to the API territory.
func fixtureTerritory(s string) (model.Territory, error) {
	switch s {
	case "peninsula", "peninsula-balears-canarias":
		return model.TerritoryPeninsula, nil
	case "ceuta-melilla":
		return model.TerritoryCeutaMelilla, nil
	}
	return "", fmt.Errorf("case territory %q: expected peninsula or ceuta-melilla", s)
}

// fixtureLocation parses the case date against its declared timezone and
// returns the location plus the date components in it.
func fixtureLocation(t *testing.T, c referenceCase) (*time.Location, int, time.Month, int) {
	t.Helper()

	loc, err := time.LoadLocation(c.Timezone)
	if err != nil {
		t.Fatalf("%s: cannot load timezone %q: %v", c.ID, c.Timezone, err)
	}

	var y, mo, d int
	if _, err := fmt.Sscanf(c.Date, "%d-%d-%d", &y, &mo, &d); err != nil || y < 1 || mo < 1 || mo > 12 || d < 1 || d > 31 {
		t.Fatalf("%s: unparsable date %q", c.ID, c.Date)
	}

	// The weekday written by hand must match the real calendar of the date:
	// a case that disagrees with the calendar is a broken case, not code.
	want, ok := map[string]time.Weekday{
		"sunday": time.Sunday, "monday": time.Monday, "tuesday": time.Tuesday,
		"wednesday": time.Wednesday, "thursday": time.Thursday, "friday": time.Friday,
		"saturday": time.Saturday,
	}[strings.ToLower(c.Weekday)]
	if !ok {
		t.Fatalf("%s: unknown weekday %q", c.ID, c.Weekday)
	}
	if got := time.Date(y, time.Month(mo), d, 12, 0, 0, 0, loc).Weekday(); got != want {
		t.Fatalf("%s: hand-written weekday %q but %s is %s", c.ID, c.Weekday, c.Date, got)
	}
	return loc, y, time.Month(mo), d
}

// casePoints builds the hourly points of the case, mapped to real instants.
func casePoints(t *testing.T, c referenceCase, loc *time.Location, y int, mo time.Month, d int) []Point {
	t.Helper()

	// Cases with explicit hours: one exact local clock hour per label, on
	// the case date.
	if c.Hours != nil {
		var pts []Point
		for _, label := range sortedHourLabels(c.Hours) {
			hh, mm := 0, 0
			if _, err := fmt.Sscanf(label, "%d:%d", &hh, &mm); err != nil || mm != 0 || hh < 0 || hh > 23 {
				t.Fatalf("%s: hour label %q is not a whole clock hour", c.ID, label)
			}
			if hh >= c.HoursInDay {
				t.Fatalf("%s: hour label %q outside its %d-hour day", c.ID, label, c.HoursInDay)
			}
			at := time.Date(y, mo, d, hh, 0, 0, 0, loc)
			if got := at.In(loc).Hour(); got != hh || got >= c.HoursInDay {
				t.Fatalf("%s: hour label %q is not a real hour of this day (got local hour %d)", c.ID, label, got)
			}
			kwh, err := model.NewKWH(c.Hours[label])
			if err != nil {
				t.Fatalf("%s: hour %q kwh: %v", c.ID, label, err)
			}
			pts = append(pts, Point{At: at, KWH: kwh})
		}
		if len(pts) == 0 {
			t.Fatalf("%s: declares an hours map without entries", c.ID)
		}
		return pts
	}

	// Cases without explicit hours: a flat 1.000 kWh per hour over the
	// declared number of hours (the DST placeholders TAR-08 and TAR-09 pin
	// their expectations by hand; the instants are the real local clock
	// hours the offset database produces, skipped and repeated included).
	kwhEvery := c.KWHEveryHour
	if kwhEvery == "" {
		kwhEvery = "1.000"
	}
	kwh, err := model.NewKWH(kwhEvery)
	if err != nil {
		t.Fatalf("%s: kwh_every_hour: %v", c.ID, err)
	}
	start := time.Date(y, mo, d, 0, 0, 0, 0, loc)
	pts := make([]Point, 0, c.HoursInDay)
	for i := 0; i < c.HoursInDay; i++ {
		pts = append(pts, Point{At: start.Add(time.Duration(i) * time.Hour), KWH: kwh})
	}
	if got := len(pts); got != c.HoursInDay {
		t.Fatalf("%s: built %d hours, want %d", c.ID, got, c.HoursInDay)
	}
	return pts
}

// sortedHourLabels iterates the hour keys in clock order for determinism.
func sortedHourLabels(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func runReferenceCase(t *testing.T, c referenceCase) {
	t.Helper()

	territory, err := fixtureTerritory(c.Territory)
	if err != nil {
		t.Fatal(err)
	}
	loc, y, mo, d := fixtureLocation(t, c)
	pts := casePoints(t, c, loc, y, mo, d)

	summary, err := Split(pts, territory)
	if err != nil {
		t.Fatalf("%s: Split: %v", c.ID, err)
	}

	// Hour counts per period: exactly the hours carrying data.
	for period, want := range map[string]int{
		"punta": summary.Totals.Hours[PeriodPunta],
		"llano": summary.Totals.Hours[PeriodLlano],
		"valle": summary.Totals.Hours[PeriodValle],
	} {
		if got, ok := c.Expected.Hours[period]; !ok {
			t.Errorf("%s: expected.hours misses %q", c.ID, period)
		} else if got != want {
			t.Errorf("%s: hours %q = %d, hand-written expectation %d", c.ID, period, want, got)
		}
	}
	if got, want := len(summary.Totals.Hours), 3; got != want {
		t.Errorf("%s: totals hours map has %d keys, want %d", c.ID, got, want)
	}

	// kWh per period, compared on the exact three-decimal scale (P-09).
	periods := map[string]string{
		"punta": summary.Totals.Punta.StringFixed(3),
		"llano": summary.Totals.Llano.StringFixed(3),
		"valle": summary.Totals.Valle.StringFixed(3),
		"total": summary.Totals.Total.StringFixed(3),
	}
	for name, want := range c.Expected.KWH {
		got, ok := periods[name]
		if !ok {
			t.Errorf("%s: unexpected expected.kwh key %q", c.ID, name)
			continue
		}
		if got != want {
			t.Errorf("%s: kwh %q = %s, hand-written expectation %s", c.ID, name, got, want)
		}
	}

	// The per-point classification must agree with PeriodOf on every point,
	// including the two distinct instants of a 25-hour day.
	var counted [3]int
	for i, ps := range summary.PerPoint {
		if ps.At != pts[i].At || !ps.KWH.Equal(pts[i].KWH.Decimal) {
			t.Errorf("%s: per-point %d: point echoed differently", c.ID, i)
		}
		want, err := PeriodOf(ps.At, territory)
		if err != nil {
			t.Fatalf("%s: PeriodOf(%s): %v", c.ID, ps.At.Format(time.RFC3339), err)
		}
		if ps.Period != want {
			t.Errorf("%s: per-point %s: Split said %s, PeriodOf said %s", c.ID, ps.At.Format(time.RFC3339), ps.Period, want)
		}
		counted[periodIndex(want)]++
	}
	if counted[periodIndex(PeriodPunta)] != summary.Totals.Hours[PeriodPunta] ||
		counted[periodIndex(PeriodLlano)] != summary.Totals.Hours[PeriodLlano] ||
		counted[periodIndex(PeriodValle)] != summary.Totals.Hours[PeriodValle] {
		t.Errorf("%s: per-point counts disagree with totals: %v vs %v", c.ID, counted, summary.Totals.Hours)
	}
}

func TestReferenceCases(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "tariff")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading testdata/tariff: %v", err)
	}
	cases := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		path := filepath.Join(dir, name)
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading %s: %v", name, err)
		}
		var c referenceCase
		if err := json.Unmarshal(raw, &c); err != nil {
			t.Fatalf("parsing %s: %v", name, err)
		}
		if c.ID == "" {
			t.Fatalf("%s: fixture without id", name)
		}
		cases++
		t.Run(c.ID, func(t *testing.T) {
			runReferenceCase(t, c)
		})
	}
	if cases < 10 {
		t.Fatalf("expected at least the ten reference cases, found %d", cases)
	}
}
