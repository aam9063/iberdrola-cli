package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	// The IANA zone database is embedded on purpose: the binary releases to
	// Windows (ADR 0001 AO-2), which ships without a system tz database, and
	// every hour of the product is a Europe/Madrid hour (AGENTS.md 5.1).
	_ "time/tzdata"
)

// Madrid is the Europe/Madrid location every legible hour uses.
func Madrid() *time.Location {
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		// Unreachable while the tzdata import is in place, and never worth a
		// wrong fallback: rendering a different city silently would corrupt
		// the whole contract of hours.
		panic(fmt.Sprintf("internal/cli: IANA tz database unavailable: %v", err))
	}
	return loc
}

// weekdayNamesES indexes short Spanish weekday names by time.Weekday
// (time.Sunday = 0). The accents of mié and sáb are Unicode only.
var weekdayNamesES = [7]string{"dom", "lun", "mar", "mié", "jue", "vie", "sáb"}

// weekdayNamesASCII is the flat-letter alternative for non-UTF-8 terminals.
var weekdayNamesASCII = [7]string{"dom", "lun", "mar", "mie", "jue", "vie", "sab"}

// monthNamesES indexes short Spanish month names, one-based January = 0.
var monthNamesES = [12]string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"}

// FormatMadrid renders a date in Madrid time as the legible weekday of 5.2:
// "lun 17 nov". The time arrives as a value; nothing here reads a clock.
func FormatMadrid(t time.Time, utf8 bool) string {
	names := weekdayNamesES
	if !utf8 {
		names = weekdayNamesASCII
	}
	t = t.In(Madrid())
	return fmt.Sprintf("%s %d %s", names[int(t.Weekday())], t.Day(), monthNamesES[t.Month()-1])
}

// FormatWeekday renders only the weekday and the day of a Madrid date:
// "lun 17", the first cell of the day table of 5.2.
func FormatWeekday(t time.Time, utf8 bool) string {
	names := weekdayNamesES
	if !utf8 {
		names = weekdayNamesASCII
	}
	t = t.In(Madrid())
	return fmt.Sprintf("%s %d", names[int(t.Weekday())], t.Day())
}

// FormatShortDate renders the consulted-at form of the provenance line:
// "28 nov, 17:40" in Madrid time.
func FormatShortDate(t time.Time, utf8 bool) string {
	t = t.In(Madrid())
	return fmt.Sprintf("%d %s, %02d:%02d", t.Day(), monthNamesES[t.Month()-1], t.Hour(), t.Minute())
}

// FormatNumber renders a decimal contract string (P-09: values travel as
// strings, exact decimal) in the es-ES legible format with a fixed number of
// decimals: thousands grouped with '.', the fraction after ',' — "1.234,56".
// The decimals are a column-wide commitment (ARRANQUE 5.2: the same number
// of decimals per column), not a per-value choice.
func FormatNumber(raw string, decimals int) (string, error) {
	d, err := decimal.NewFromString(strings.TrimSpace(raw))
	if err != nil {
		return "", fmt.Errorf("render needs a decimal contract string, got %q: %w", raw, err)
	}
	fixed := d.StringFixed(int32(decimals)) // always '.' as the decimal mark
	negative := strings.HasPrefix(fixed, "-")
	fixed = strings.TrimPrefix(fixed, "-")
	intPart, frac, _ := strings.Cut(fixed, ".")

	var b strings.Builder
	if negative {
		b.WriteByte('-')
	}
	b.WriteString(groupByThousands(intPart))
	if decimals > 0 {
		b.WriteByte(',')
		b.WriteString(frac)
	}
	return b.String(), nil
}

// groupByThousands inserts '.' every three digits of an integer part.
func groupByThousands(digits string) string {
	n := len(digits)
	if n <= 3 {
		return digits
	}
	var b strings.Builder
	head := n % 3
	if head > 0 {
		b.WriteString(digits[:head])
	}
	for i := head; i < n; i += 3 {
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}

// asciiTrail maps the few non-ASCII presentation glyphs the renders may emit
// to their flat-letter ASCII alternatives. It is presentation only: --json
// keeps the original.
var asciiTrail = map[rune]rune{
	'á': 'a', 'é': 'e', 'í': 'i', 'ó': 'o', 'ú': 'u', 'ü': 'u', 'ñ': 'n',
	'Á': 'A', 'É': 'E', 'Í': 'I', 'Ó': 'O', 'Ú': 'U', 'Ü': 'U', 'Ñ': 'N',
	'…': '.', '·': '-', '—': '-', '–': '-', '─': '-', '’': '-',
}

// toASCII flattens a presentation string for a terminal without UTF-8.
func toASCII(s string) string {
	if !needsASCII(s) {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		if repl, ok := asciiTrail[r]; ok {
			b.WriteRune(repl)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func needsASCII(s string) bool {
	for _, r := range s {
		if r > 127 {
			return true
		}
	}
	return false
}
