package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// The sample renders of CORE-01: the two shapes every later command copies
// its legible output from (docs/ARRANQUE.md 5.2) — a weekly table of day
// rows and a daily table of hourly rows. They carry NO domain types: each
// row arrives with its raw decimal contract strings and its Madrid time as
// a value, so the goldens exercise the full pipeline of the primitives
// (format, table, bars, cards, wrap, palette, provenance) without inventing
// a model.

// DayRow is one day of the weekly sample: the day in Europe/Madrid and the
// raw decimals of the totals (missingCell where nothing is known).
type DayRow struct {
	Day time.Time
	// Total, Punta, Llano, Valle are decimal contract strings, never floats.
	Total string
	Punta string
	Llano string
	Valle string
}

// HourRow is one hour of the daily sample.
type HourRow struct {
	Hour int // 0..23, Madrid
	// Kwh is the decimal contract string; missingCell marks an hour without
	// data — a gap, never a zero.
	Kwh string
	// Period is the legible tariff-period text ("valle", "punta", "llano")
	// that the source reports for the hour.
	Period string
}

// noticeText is the non-affiliation every provenance must carry
// (ARRANQUE 5.2, 2.6).
const noticeText = "Proyecto independiente, no afiliado a Iberdrola, i-DE ni Datadis"

// RenderDaySample renders the day-shaped sample (a weekly table at or above
// 60 columns, vertical cards below) ending with the provenance lines. All
// times arrive as values; nothing here reads a clock.
func RenderDaySample(alias, cups, source string, rows []DayRow,
	dataThrough, consultedAt time.Time, width int, p Palette, utf8 bool) (string, error) {
	if len(rows) == 0 {
		return "", fmt.Errorf("the day sample needs at least one row")
	}
	heading := fmt.Sprintf("Consumo · %s (%s) · semana %d-%d %s %d",
		alias, cups,
		rows[0].Day.In(Madrid()).Day(), rows[len(rows)-1].Day.In(Madrid()).Day(),
		monthNamesES[rows[len(rows)-1].Day.In(Madrid()).Month()-1],
		rows[len(rows)-1].Day.In(Madrid()).Year())
	if !utf8 {
		heading = toASCII(heading)
	}

	var b strings.Builder
	b.WriteString(strings.Join(headingLines(heading, source, width, p), "\n") + "\n\n")

	var body string
	var err error
	if width < 60 {
		body, err = renderDayCards(rows, width, p, utf8)
	} else {
		body, err = renderDayTable(rows, width, p, utf8)
	}
	if err != nil {
		return "", err
	}
	b.WriteString(body + "\n")

	prov, err := provenanceLines(source, dataThrough, consultedAt, width, p, utf8)
	if err != nil {
		return "", err
	}
	b.WriteString(prov)
	return b.String(), nil
}

// RenderHourSample renders the hour-shaped sample (an hourly table with its
// bars, the peak/total footer, and the provenance lines). The hours are the
// data of `day`.
func RenderHourSample(alias, source string, day time.Time, rows []HourRow,
	dataThrough, consultedAt time.Time, width int, p Palette, utf8 bool) (string, error) {
	if len(rows) == 0 {
		return "", fmt.Errorf("the hour sample needs at least one row")
	}
	heading := fmt.Sprintf("Consumo por hora · %s · %s %d",
		alias, FormatMadrid(day, utf8), day.In(Madrid()).Year())
	if !utf8 {
		heading = toASCII(heading)
	}

	var b strings.Builder
	b.WriteString(strings.Join(headingLines(heading, source, width, p), "\n") + "\n\n")
	table, err := renderHourTable(rows, width, p, utf8)
	if err != nil {
		return "", err
	}
	b.WriteString(table)
	footer, err := hourFooter(rows, utf8)
	if err != nil {
		return "", err
	}
	for _, line := range wrap(footer, width) {
		b.WriteString(p.Muted(line) + "\n")
	}
	b.WriteString("\n")
	prov, err := provenanceLines(source, dataThrough, consultedAt, width, p, utf8)
	if err != nil {
		return "", err
	}
	b.WriteString(prov)
	return b.String(), nil
}

// renderDayTable lays the weekly rows out with the generic table. The bar
// column reuses the Total of its row, scaled to the weekly maximum.
func renderDayTable(rows []DayRow, width int, p Palette, utf8 bool) (string, error) {
	tab := NewTable(
		Column{Title: "Día"},
		Column{Title: "Total", Numeric: true, Decimals: 2, Unit: "kWh"},
		Column{Title: "Punta", Numeric: true, Decimals: 2},
		Column{Title: "Llano", Numeric: true, Decimals: 2},
		Column{Title: "Valle", Numeric: true, Decimals: 2},
		Column{Title: "", Bar: true, Shrink: true},
	)
	for _, row := range rows {
		tab.AddRow(FormatWeekday(row.Day, utf8), row.Total, row.Punta, row.Llano, row.Valle, row.Total)
	}
	tab.AddRule()
	totals, err := rowTotals(rows)
	if err != nil {
		return "", err
	}
	tab.AddTotalRow("Total", append(totals, missingCell)...)
	return tab.Render(width, p, utf8)
}

// rowTotals sums each numeric column of the weekly rows, in column order. The
// aggregate goes under the table ("Total 74,18 kWh" in the example) and is
// computed with exact decimal, never float (P-09).
func rowTotals(rows []DayRow) ([]string, error) {
	pickers := []func(DayRow) string{
		func(r DayRow) string { return r.Total },
		func(r DayRow) string { return r.Punta },
		func(r DayRow) string { return r.Llano },
		func(r DayRow) string { return r.Valle },
	}
	out := make([]string, 0, len(pickers))
	for _, pick := range pickers {
		value, err := sumRaw(rows, pick)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}

// sumRaw adds one column of the rows. A cell without data is skipped — it is
// not a zero (P-04) — but a malformed number is an error: a total that
// silently drops a value is worse than no total.
func sumRaw(rows []DayRow, pick func(DayRow) string) (string, error) {
	sum := decimal.Zero
	for _, r := range rows {
		raw := strings.TrimSpace(pick(r))
		if raw == "" || raw == missingCell {
			continue
		}
		d, err := decimal.NewFromString(raw)
		if err != nil {
			return "", fmt.Errorf("day row total: %q is not a decimal: %w", raw, err)
		}
		sum = sum.Add(d)
	}
	return sum.String(), nil
}

// renderDayCards lays the weekly rows out as vertical cards below 60
// columns: one title per day and its numbers as labelled fields (ARRANQUE
// 5.2), wrapped to the width.
func renderDayCards(rows []DayRow, width int, p Palette, utf8 bool) (string, error) {
	var b strings.Builder
	for i, row := range rows {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(p.Heading(FormatMadrid(row.Day, utf8)) + "\n")
		stats, err := formatDayStats(row, utf8)
		if err != nil {
			return "", err
		}
		for _, line := range wrap(stats, width-2) {
			b.WriteString("  " + line + "\n")
		}
	}
	return b.String(), nil
}

// formatDayStats renders the numbers of one day card in es-ES format with
// the same decimals the table uses for them (two, pretty).
func formatDayStats(row DayRow, utf8 bool) (string, error) {
	total, err := FormatNumber(row.Total, 2)
	if err != nil {
		return "", err
	}
	punta, err := FormatNumber(row.Punta, 2)
	if err != nil {
		return "", err
	}
	llano, err := FormatNumber(row.Llano, 2)
	if err != nil {
		return "", err
	}
	valle, err := FormatNumber(row.Valle, 2)
	if err != nil {
		return "", err
	}
	stats := "total " + total + " kWh · punta " + punta + " · llano " + llano + " · valle " + valle
	if !utf8 {
		stats = toASCII(stats)
	}
	return stats, nil
}

// renderHourTable lays the hourly rows out with the generic table. The bar
// column is one cell wide, like the hour example of 5.2, and a missing hour
// shows its status as text in the Periodo column.
func renderHourTable(rows []HourRow, width int, p Palette, utf8 bool) (string, error) {
	tab := NewTable(
		Column{Title: "Hora"},
		Column{Title: "kWh", Numeric: true, Decimals: 2},
		Column{Title: "", Bar: true, Shrink: true},
		Column{Title: "Periodo"},
	)
	for _, row := range rows {
		period := row.Period
		if row.Kwh == missingCell {
			period = StatusCell(StatusMissing, utf8, p)
		}
		tab.AddRow(fmt.Sprintf("%02d", row.Hour), row.Kwh, row.Kwh, period)
	}
	return tab.Render(width, p, utf8)
}

// hourFooter builds the footer of the hour sample ("Pico: … · Total … ·
// Horas sin dato: …") from the exact decimals of the rows.
func hourFooter(rows []HourRow, utf8 bool) (string, error) {
	sum := decimal.Zero
	peakKwh := ""
	peakDec := decimal.Zero
	peakHour := 0
	missing := []int{}
	for _, row := range rows {
		if row.Kwh == missingCell {
			missing = append(missing, row.Hour)
			continue
		}
		d, err := decimal.NewFromString(row.Kwh)
		if err != nil {
			return "", fmt.Errorf("hour %02d: %w", row.Hour, err)
		}
		sum = sum.Add(d)
		if peakKwh == "" {
			peakHour, peakKwh, peakDec = row.Hour, row.Kwh, d
			continue
		}
		if d.Cmp(peakDec) > 0 {
			peakHour, peakKwh, peakDec = row.Hour, row.Kwh, d
		}
	}
	peak, err := FormatNumber(peakKwh, 2)
	if err != nil {
		return "", err
	}
	total, err := FormatNumber(sum.String(), 2)
	if err != nil {
		return "", err
	}
	footer := fmt.Sprintf("Pico: %02d:00-%02d:00 con %s kWh · Total %s kWh", peakHour, peakHour+1, peak, total)
	switch len(missing) {
	case 0:
		footer += " · Horas sin dato: ninguna"
	default:
		places := ""
		for _, h := range missing {
			places += fmt.Sprintf(" %02d:00-%02d:00", h, h+1)
		}
		footer += fmt.Sprintf(" · Horas sin dato: %d (", len(missing)) + strings.Join(
			strings.Fields(places), ", ") + ")"
	}
	return footer, nil
}

// provenanceLines builds the closing lines of every render (ARRANQUE 5.2):
// data complete until (the through instant given, in Madrid time), consulted
// at, and the non-affiliation notice. Each line wraps to width.
func provenanceLines(source string, dataThrough, consultedAt time.Time, width int, p Palette, utf8 bool) (string, error) {
	in := Madrid()
	through := dataThrough.In(in)
	consulted := consultedAt.In(in)
	line1 := fmt.Sprintf("Datos completos hasta el %s a las %02d:%02d (Madrid) · consultado el %s",
		FormatMadrid(through, utf8), through.Hour(), through.Minute(), FormatShortDate(consulted, utf8))
	line2 := "Fuente: " + source + " · " + noticeText
	if !utf8 {
		line1, line2 = toASCII(line1), toASCII(line2)
	}
	var b strings.Builder
	for _, raw := range []string{line1, line2} {
		for _, line := range wrap(raw, width) {
			b.WriteString(p.Muted(line) + "\n")
		}
	}
	return b.String(), nil
}

// headingLines renders the heading: the subject line left (wrapped when it
// is too long) and the source right-aligned, on the same line when at least
// two spare cells remain and on its own right-aligned line otherwise.
func headingLines(left, right string, width int, p Palette) []string {
	if right != "" {
		if pad := width - stringWidth(left) - stringWidth(right); pad >= 2 {
			return []string{p.Heading(left + strings.Repeat(" ", pad) + right)}
		}
		lines := wrap(left, width)
		last := len(lines) - 1
		if pad := width - stringWidth(lines[last]) - stringWidth(right); pad >= 2 {
			lines[last] += strings.Repeat(" ", pad) + right
			return colorizeHeading(lines, p)
		}
		// The source gets its own right-aligned line below the heading.
		lines = append(lines, strings.Repeat(" ", width-stringWidth(right))+right)
		return colorizeHeading(lines, p)
	}
	return colorizeHeading(wrap(left, width), p)
}

// colorizeHeading paints each wrapped heading line; the palette adds only
// zero-width escape sequences, so widths stay measured on the plain text.
func colorizeHeading(lines []string, p Palette) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = p.Heading(line)
	}
	return out
}
