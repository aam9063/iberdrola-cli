package cli

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// testdata/render holds the golden fixtures of every render the primitives
// produce (docs/ARRANQUE.md 5.2: golden of each legible render at 100 and 60
// columns, with and without colour, UTF-8 and ASCII). Update them with
//
//	go test ./internal/cli -run Golden -update
//
// and always eyeball the changed fixture before committing: a golden change
// must be approved by the eye, never silently.
var updateGoldens = flag.Bool("update", false, "rewrite the golden fixtures of testdata/render")

var goldenDir = filepath.Join("..", "..", "testdata", "render")

func goldenPath(name string) string {
	return filepath.Join(goldenDir, name+".golden.txt")
}

// The fixed data values the samples render with: no render code reads a
// clock, timestamps arrive as values. The week is the real 2026 calendar:
// 16-11-2026 (Monday) to 22-11-2026 (Sunday), consulted on 28-11-2026.
var (
	sampleSource     = "Datadis"
	sampleAlias      = "casa"
	sampleMaskedCUPS = "ES0021…AB1F"

	sampleDay         = time.Date(2026, 11, 19, 12, 0, 0, 0, Madrid())
	sampleThrough     = time.Date(2026, 11, 22, 23, 59, 59, 0, Madrid())
	sampleHourThrough = time.Date(2026, 11, 19, 23, 59, 59, 0, Madrid())
	sampleConsultedAt = time.Date(2026, 11, 28, 17, 40, 0, 0, Madrid())
)

// daySampleRows is the invented fixture of the weekly sample. Three tariff
// periods per day, the totals consistent by construction:
// punta 14.80, llano 21.35, valle 33.83, total 69.98.
func daySampleRows() []DayRow {
	return []DayRow{
		{Day: time.Date(2026, 11, 16, 0, 0, 0, 0, Madrid()), Total: "11.420", Punta: "3.100", Llano: "4.020", Valle: "4.300"},
		{Day: time.Date(2026, 11, 17, 0, 0, 0, 0, Madrid()), Total: "10.870", Punta: "2.950", Llano: "3.800", Valle: "4.120"},
		{Day: time.Date(2026, 11, 18, 0, 0, 0, 0, Madrid()), Total: "12.050", Punta: "3.400", Llano: "4.150", Valle: "4.500"},
		{Day: time.Date(2026, 11, 19, 0, 0, 0, 0, Madrid()), Total: "8.550", Punta: "2.200", Llano: "3.330", Valle: "3.020"},
		{Day: time.Date(2026, 11, 20, 0, 0, 0, 0, Madrid()), Total: "8.800", Punta: "2.050", Llano: "3.640", Valle: "3.110"},
		{Day: time.Date(2026, 11, 21, 0, 0, 0, 0, Madrid()), Total: "8.650", Punta: "1.100", Llano: "2.410", Valle: "5.140"},
		{Day: time.Date(2026, 11, 22, 0, 0, 0, 0, Madrid()), Total: "9.640", Punta: "0.000", Llano: "0.000", Valle: "9.640"},
	}
}

// hourSampleRows is the invented fixture of the daily sample: 24 hours of
// 2026-11-19 with one hour without data (05:00). Peak at 20:00 with 1.10,
// total 11.86 — consistent by construction.
func hourSampleRows() []HourRow {
	v := func(h int) HourRow { return HourRow{Hour: h, Kwh: hourValues[h], Period: hourPeriods[h]} }
	rows := make([]HourRow, 0, 24)
	for h := 0; h < 24; h++ {
		rows = append(rows, v(h))
	}
	return rows
}

var hourValues = [...]string{
	"0.210", "0.180", "0.130", "0.090", "0.070", "-", "0.340", "0.550",
	"0.620", "0.440", "0.380", "0.360", "0.380", "0.950", "0.870", "0.720",
	"0.660", "0.610", "0.580", "0.520", "1.100", "0.870", "0.740", "0.490",
}

// 2.0TD winter hours of the invented day: punta 09-13 and 18-22, llano
// 08 and 14-17, valle the rest; the missing hour carries no period.
var hourPeriods = [...]string{
	"valle", "valle", "valle", "valle", "valle", "", "valle", "valle",
	"llano", "punta", "punta", "punta", "punta", "punta", "llano", "llano",
	"llano", "llano", "punta", "punta", "punta", "punta", "punta", "valle",
}

func renderDailyGolden(width int, color, utf8 bool) (string, error) {
	return RenderDaySample(sampleAlias, sampleMaskedCUPS, sampleSource, daySampleRows(),
		sampleThrough, sampleConsultedAt, width, Palette{Color: color}, utf8)
}

func renderHourGolden(width int, color, utf8 bool) (string, error) {
	return RenderHourSample(sampleAlias, sampleSource, sampleDay, hourSampleRows(),
		sampleHourThrough, sampleConsultedAt, width, Palette{Color: color}, utf8)
}

// TestGoldenDayRenders pins the day-shaped sample: the full-width table at
// 100 and 60 columns, with and without colour, UTF-8 and ASCII, the vertical
// card layout below 60, and the squeezed bar at 40 columns.
func TestGoldenDayRenders(t *testing.T) {
	cases := []struct {
		name        string
		width       int
		color, utf8 bool
	}{
		{"day-100-utf8-color", 100, true, true},
		{"day-100-utf8-nocolor", 100, false, true},
		{"day-100-ascii-nocolor", 100, false, false},
		{"day-60-utf8-nocolor", 60, false, true},
		{"day-50-utf8-nocolor", 50, false, true},
		{"day-40-utf8-nocolor", 40, false, true},
	}
	for _, tc := range cases {
		got, err := renderDailyGolden(tc.width, tc.color, tc.utf8)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if !strings.Contains(got, "Proyecto") || !strings.Contains(got, "afiliado") {
			t.Errorf("%s does not carry the non-affiliation notice:\n%s", tc.name, got)
		}
		checkGolden(t, tc.name, got)
	}
}

// TestGoldenHourRenders pins the hour-shaped sample, including the hour
// without data (a gap and "· sin dato", never a zero bar) at 100 columns in
// both alphabets.
func TestGoldenHourRenders(t *testing.T) {
	got, err := renderHourGolden(100, false, true)
	if err != nil {
		t.Fatalf("hour render: %v", err)
	}
	if n := strings.Count(got, "· sin dato"); n != 1 {
		t.Errorf("exactly one hour without data in the fixture, found %d:\n%s", n, got)
	}
	checkGolden(t, "hour-100-utf8-nocolor", got)

	ascii, err := renderHourGolden(100, false, false)
	if err != nil {
		t.Fatalf("hour render ascii: %v", err)
	}
	checkGolden(t, "hour-100-ascii-nocolor", ascii)
}

// TestProvenanceAlwaysLast pins the mandated closing lines of every render:
// source, data complete until (Madrid), consulted at, and the non-affiliation
// notice.
func TestProvenanceAlwaysLast(t *testing.T) {
	out, err := renderDailyGolden(100, false, true)
	if err != nil {
		t.Fatalf("RenderDaySample: %v", err)
	}
	if !strings.Contains(out, "Datos completos hasta el dom 22 nov a las 23:59") {
		t.Errorf("the render must state data_through in Madrid time:\n%s", out)
	}
	if !strings.Contains(out, "consultado el 28 nov, 17:40") {
		t.Errorf("the render must state the consultation instant:\n%s", out)
	}
	if !strings.Contains(out, "Fuente: Datadis") {
		t.Errorf("the render must state its source:\n%s", out)
	}
	// The rule is "always the final line", not "somewhere": the closing lines
	// are the last thing a user (or an agent) reads, and a formatter that
	// appends anything after them breaks the contract silently.
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	last := lines[len(lines)-1]
	if !strings.Contains(last, "no afiliado") {
		t.Errorf("the non-affiliation notice must be the final line, got %q", last)
	}
	provenance := lines[len(lines)-2]
	if !strings.Contains(provenance, "Datos completos hasta") || !strings.Contains(provenance, "consultado el") {
		t.Errorf("the provenance block must close the render, got %q", provenance)
	}
}

// checkGolden compares got against the fixture; with -update it rewrites the
// fixture instead.
func checkGolden(t *testing.T, name, got string) {
	t.Helper()
	path := goldenPath(name)
	if *updateGoldens {
		if err := os.MkdirAll(goldenDir, 0o755); err != nil {
			t.Fatalf("create %s: %v", goldenDir, err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatalf("update %s: %v", path, err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read fixture %s (run with -update once): %v", path, err)
	}
	if string(want) != got {
		t.Errorf("%s does not match the golden fixture; rerun with -update after eyeballing the diff", name)
	}
}
