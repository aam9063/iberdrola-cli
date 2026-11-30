package cli

import (
	"os"
	"strings"
	"testing"
	"time"
)

// TestFormatNumberPinsEsES pins the es-ES number format (ARRANQUE 5.2) and
// the fixed-decimals-per-column rule: every value of a column is committed
// to the same number of decimals the column declares.
func TestFormatNumberPinsEsES(t *testing.T) {
	cases := []struct {
		raw      string
		decimals int
		want     string
	}{
		{"74.180", 3, "74,180"},
		{"11.42", 2, "11,42"},
		{"11.4", 2, "11,40"},
		{"1234567.8", 2, "1.234.567,80"},
		{"0", 2, "0,00"},
		{"-4.55", 2, "-4,55"},
		{"-0.005", 2, "-0,01"},
	}
	for _, tc := range cases {
		got, err := FormatNumber(tc.raw, tc.decimals)
		if err != nil {
			t.Fatalf("FormatNumber(%q): %v", tc.raw, err)
		}
		if got != tc.want {
			t.Errorf("FormatNumber(%q, %d) = %q, want %q", tc.raw, tc.decimals, got, tc.want)
		}
	}
	if _, err := FormatNumber("not a decimal", 2); err == nil {
		t.Error("a value that is not a decimal contract string must be an error, not a guess")
	}
}

// TestFormatMadridPinsSpanishDates pins the Madrid weekday/month rendering of
// 5.2 ("lun 17 nov") against the real 2026 calendar (1-11-2026 is a Sunday,
// so 16-11-2026 is a Monday), with the accents of mié and sáb only in UTF-8.
func TestFormatMadridPinsSpanishDates(t *testing.T) {
	madrid := func(day int) time.Time {
		return time.Date(2026, 11, day, 12, 0, 0, 0, Madrid())
	}
	cases := []struct {
		day                 int
		utf8Want, asciiWant string
	}{
		{16, "lun 16 nov", "lun 16 nov"},
		{17, "mar 17 nov", "mar 17 nov"},
		{18, "mié 18 nov", "mie 18 nov"},
		{21, "sáb 21 nov", "sab 21 nov"},
		{22, "dom 22 nov", "dom 22 nov"},
	}
	for _, tc := range cases {
		if got := FormatMadrid(madrid(tc.day), true); got != tc.utf8Want {
			t.Errorf("FormatMadrid(%d nov) = %q, want %q", tc.day, got, tc.utf8Want)
		}
		if got := FormatMadrid(madrid(tc.day), false); got != tc.asciiWant {
			t.Errorf("FormatMadrid(%d nov, ascii) = %q, want %q", tc.day, got, tc.asciiWant)
		}
	}
	if got := FormatWeekday(madrid(19), true); got != "jue 19" {
		t.Errorf("FormatWeekday = %q", got)
	}
}

// TestFormatShortDatePinsConsultedAt pins the consulted-at form of the
// provenance line: day and month, then the Madrid clock ("28 nov, 17:40").
func TestFormatShortDatePinsConsultedAt(t *testing.T) {
	got := FormatShortDate(time.Date(2026, 11, 28, 17, 40, 0, 0, Madrid()), true)
	if want := "28 nov, 17:40"; got != want {
		t.Errorf("FormatShortDate = %q, want %q", got, want)
	}
}

// TestBarLevelPinsTheRampAndTheGap pins the text bars (ARRANQUE 5.2): the
// Unicode ramp scales a value to its column maximum, a real zero is the
// lowest block, a missing value is a gap (an EMPTY cell, never a zero-length
// bar), and the ASCII fallback is '#'.
func TestBarLevelPinsTheRampAndTheGap(t *testing.T) {
	cases := []struct {
		value, max string
		utf8       bool
		want       string
	}{
		{"12.050", "12.050", true, "█"},
		{"6.025", "12.050", true, "▅"},
		{"3.010", "12.050", true, "▂"},
		{"0.000", "12.050", true, "▁"},
		{"12.050", "12.050", false, "#"},
		{"0.000", "12.050", false, "#"},
	}
	for _, tc := range cases {
		got, err := BarLevel(tc.value, tc.max, tc.utf8)
		if err != nil {
			t.Fatalf("BarLevel(%q): %v", tc.value, err)
		}
		if got != tc.want {
			t.Errorf("BarLevel(%q, %q, utf8=%v) = %q, want %q", tc.value, tc.max, tc.utf8, got, tc.want)
		}
	}
	gap, err := BarLevel("-", "12.050", true)
	if err != nil {
		t.Fatalf("BarLevel gap: %v", err)
	}
	if gap != "" {
		t.Errorf("a missing value must be a gap, got %q (any bar would lie)", gap)
	}
	if _, err := BarLevel("3.10", "not-a-decimal", true); err == nil {
		t.Error("an invalid scale maximum must be an error")
	}
}

// TestBarColumnOfOnlyZerosRenderable pins the case a real user hits: a week
// with no consumption at all. Every value zero is a column of real zeros at
// the lowest level, not an error, and it must not be confused with an hour or
// a day without data.
func TestBarColumnOfOnlyZerosRenderable(t *testing.T) {
	tab := NewTable(
		Column{Title: "Día"},
		Column{Title: "Total", Numeric: true, Decimals: 2, Unit: "kWh"},
		Column{Title: "", Bar: true, Shrink: true},
	)
	tab.AddRow("lun 16", "0.000", "0.000")
	tab.AddRow("mar 17", "0.000", "0.000")
	tab.AddRule()
	tab.AddTotalRow("Total", "0.000", missingCell)

	out, err := tab.Render(100, Palette{Color: false}, true)
	if err != nil {
		t.Fatalf("a column of real zeros must render, got: %v", err)
	}
	if !strings.Contains(out, "▁") {
		t.Errorf("a real zero is the lowest bar level:\n%s", out)
	}
	if strings.Contains(out, "sin dato") {
		t.Errorf("a real zero is not missing data:\n%s", out)
	}
}

// TestStatusSymbolsYellText pins that the status is symbol AND text, never
// colour alone (ARRANQUE 5.2).
func TestStatusSymbolsYellText(t *testing.T) {
	cases := []struct {
		status string
		utf8   bool
		symbol string
		label  string
	}{
		{StatusReal, true, "●", "real"},
		{StatusReal, false, "*", "real"},
		{StatusEstimated, true, "◌", "estimado"},
		{StatusEstimated, false, "o", "estimado"},
		{StatusMissing, true, "·", "sin dato"},
		{StatusMissing, false, ".", "sin dato"},
	}
	for _, tc := range cases {
		if got := StatusSymbol(tc.status, tc.utf8); got != tc.symbol {
			t.Errorf("StatusSymbol(%q, utf8=%v) = %q, want %q", tc.status, tc.utf8, got, tc.symbol)
		}
		if got := StatusLabel(tc.status, tc.utf8); got != tc.label {
			t.Errorf("StatusLabel(%q, utf8=%v) = %q, want %q", tc.status, tc.utf8, got, tc.label)
		}
	}
	if got := StatusLabel("surprise", true); got != "surprise" {
		t.Errorf("an unknown status must fall through as-is, got %q", got)
	}
}

// TestPaletteFromEnv pins NO_COLOR, TERM=dumb and the --no-color hook (the
// flag itself lands with the first command; the palette must honour it).
func TestPaletteFromEnv(t *testing.T) {
	// A test binary's stdout is a pipe, so the terminal seam is replaced: the
	// point of the test is the environment, not the machine it runs on.
	original := isTerminal
	t.Cleanup(func() { isTerminal = original })
	isTerminal = func(*os.File) bool { return true }

	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	if !PaletteFromEnv().Color {
		t.Error("an empty NO_COLOR plus a real terminal means colour stays on")
	}
	t.Setenv("NO_COLOR", "1")
	if PaletteFromEnv().Color {
		t.Error("NO_COLOR must turn colour off")
	}
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	if PaletteFromEnv().Color {
		t.Error("TERM=dumb must turn colour off")
	}

	// Not a terminal: no SGR codes may reach a pipe. This is the case that a
	// lipgloss-free palette has to handle explicitly.
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	isTerminal = func(*os.File) bool { return false }
	if PaletteFromEnv().Color {
		t.Error("piped output must be plain text")
	}

	p := PaletteFromEnv()
	p.Color = true
	p.DisableColor()
	if p.Color {
		t.Error("DisableColor must switch the palette off (--no-color)")
	}
}

// TestTableAlignsNumericColumnsRight pins the table primitive: numeric cells
// right-aligned, text cells left-aligned, the unit attached, one fixed
// decimal count per column and the rule before the Total row.
func TestTableAlignsNumericColumnsRight(t *testing.T) {
	tab := NewTable(
		Column{Title: "Día"},
		Column{Title: "Total", Numeric: true, Decimals: 2, Unit: "kWh"},
	)
	tab.AddRow("lun 17", "11.420")
	tab.AddRow("mar 18", "10.870")
	tab.AddRow("dom 23", "9.640")
	tab.AddRule()
	tab.AddTotalRow("Total", "69.980")
	out, err := tab.Render(100, Palette{Color: false}, true)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	for _, want := range []string{"11,42 kWh", "10,87 kWh", "9,64 kWh", "69,98 kWh"} {
		if !strings.Contains(out, want) {
			t.Errorf("the table lost %q:\n%s", want, out)
		}
	}
	// The "kWh" unit ends at the same column edge in every row, including
	// the footer: that edge is the right alignment.
	var edges []int
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if i := strings.LastIndex(line, "kWh"); i >= 0 {
			edges = append(edges, i)
		}
	}
	for _, e := range edges {
		if e != edges[0] {
			t.Fatalf("the numeric column is not right-aligned:\n%s", out)
		}
	}
	if len(edges) != 4 {
		t.Fatalf("expected 4 rows carrying a value, found %d:\n%s", len(edges), out)
	}
}

// TestTableRejectsANonDecimalCell pins P-09 at render: numeric columns only
// carry decimal contract strings, and garbage is an error, not a silent
// reformat.
func TestTableRejectsANonDecimalCell(t *testing.T) {
	tab := NewTable(Column{Title: "Total", Numeric: true, Decimals: 2})
	tab.AddRow("not a decimal")
	if _, err := tab.Render(100, Palette{}, true); err == nil {
		t.Fatal("a numeric column must reject a value that is not a decimal string")
	}
}

// TestTableShrinksTheBarColumn pins the narrow behaviour of the bar column:
// it gives up width before anything numeric is squeezed, down to a single
// cell.
func TestTableShrinksTheBarColumn(t *testing.T) {
	tab := NewTable(
		Column{Title: "Día"},
		Column{Title: "Total", Numeric: true, Decimals: 2, Unit: "kWh"},
		Column{Title: "", Bar: true, Shrink: true},
	)
	tab.AddRow("lun 17", "11.420", "11.420")
	wide, err := tab.Render(40, Palette{}, true)
	if err != nil {
		t.Fatalf("Render wide: %v", err)
	}
	short, err := tab.Render(20, Palette{}, true)
	if err != nil {
		t.Fatalf("Render short: %v", err)
	}
	if !strings.Contains(wide, "████████████") {
		t.Errorf("the wide table lost its bar:\n%s", wide)
	}
	if !strings.Contains(short, "█") || strings.Contains(short, "██") {
		t.Errorf("the bar column must shrink down to one cell and no further:\n%s", short)
	}
}

// TestWrapRespectsWordBoundaries pins the wrapper used by the provenance and
// heading lines: break on words, hard-split single words longer than width,
// never exceed the width.
func TestWrapRespectsWordBoundaries(t *testing.T) {
	text := "independienteproyectosupercalifragilisticexpialidocious con palabras sueltas"
	lines := wrap(text, 20)
	for _, line := range lines {
		if w := stringWidth(line); w > 20 {
			t.Errorf("wrapped line is %d wide (max 20): %q", w, line)
		}
	}
	if len(lines) < 3 {
		t.Fatalf("a long line at width 20 wraps to several lines, got %d: %q", len(lines), lines)
	}
	if strings.ReplaceAll(strings.Join(lines, ""), " ", "") != strings.ReplaceAll(text, " ", "") {
		t.Errorf("wrap must not lose or invent words:\n%q vs\n%q", lines, text)
	}
}
