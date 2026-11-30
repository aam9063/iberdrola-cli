package cli

import (
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// Column is one column of the generic table. Numeric and Bar cells receive
// the RAW decimal contract string of the value (P-09) — the table formats
// them, so the fixed decimals per column are a property of the table, not
// of every caller. A missing numeric cell carries missingCell and renders
// as "-"; a bar cell renders as a gap.
type Column struct {
	// Title is the user-visible header (Spanish legible text).
	Title string
	// Numeric marks a value column: right-aligned, formatted with Decimals.
	Numeric bool
	// Decimals is the fixed fraction digit count for a Numeric column.
	Decimals int
	// Unit is printed after the number with one space (e.g. "kWh", "€").
	Unit string
	// Bar marks a bar column: cells are decimal strings rendered by BarCell,
	// scaled to the maximum of its own cells. Decorative: it shrinks to the
	// available space and drops out when no room is left for it.
	Bar bool
	// Shrink marks the decorative column allowed to lose width (the trailing
	// bar column of the list renders).
	Shrink bool
}

// ruleMarker marks the horizontal rule drawn between two rows.
const ruleMarker = "\x00rule\x00"

// defaultBarWidth is the natural width of a bar column when space allows
// (the shape of the 5.2 example: a constant-width bar per row).
const defaultBarWidth = 12

// Table is the generic aligned table: text columns left, numeric (and their
// headers) right, one fixed decimal count per numeric column, and a bar
// column scaled to its own maximum. Rows carry exactly one cell per column;
// a single ruleMarker cell (AddRule) draws the separator line.
type Table struct {
	cols []Column
	rows [][]string
}

// NewTable builds a table with one column per spec.
func NewTable(cols ...Column) *Table {
	return &Table{cols: cols}
}

// AddRow appends one row of cells, one per column.
func (t *Table) AddRow(cells ...string) {
	t.rows = append(t.rows, cells)
}

// AddRule appends a horizontal separator line before the next row.
func (t *Table) AddRule() {
	t.rows = append(t.rows, []string{ruleMarker})
}

// AddTotalRow appends the footer aggregate row ("Total …") that a rule
// introduces; the same cell contract as AddRow.
func (t *Table) AddTotalRow(label string, values ...string) {
	t.rows = append(t.rows, append([]string{label}, values...))
}

// Render lays the collected rows out within width cells. utf8 flips the
// ASCII fallback of bars and of the rule line; the palette paints headers
// and bar columns through later renderers. No line may exceed width: the
// Shrink bar column gives way first and drops out when no room is left.
// A table that cannot fit otherwise is an error, never a wider line.
func (t *Table) Render(width int, p Palette, utf8 bool) (string, error) {
	if len(t.cols) == 0 {
		return "", nil
	}
	disp, err := t.displayCells()
	if err != nil {
		return "", err
	}

	barIdx := -1
	for c, col := range t.cols {
		if col.Bar && col.Shrink {
			barIdx = c
		}
	}

	// Widths: every cell already carries its display form except bar cells,
	// which are still raw decimal strings at this point.
	widths := make([]int, len(t.cols))
	for c, col := range t.cols {
		widths[c] = stringWidth(p.Heading(col.Title))
		if c == barIdx {
			widths[c] = 0
			continue
		}
		for _, row := range disp {
			if len(row) == 1 && row[0] == ruleMarker {
				continue // the rule closes, it does not size columns
			}
			if w := stringWidth(row[c]); w > widths[c] {
				widths[c] = w
			}
		}
	}

	// Decide the fate of the bar column within width.
	fixedSum := 0
	for c := range t.cols {
		if c != barIdx {
			fixedSum += widths[c]
		}
	}
	gapsBeforeBar := 2 * (len(t.cols) - 1)
	barW := 0
	if barIdx >= 0 {
		availForBar := width - fixedSum - (gapsBeforeBar - 2) // minus the bar gap, added back later
		if availForBar > width {
			availForBar = width
		}
		barW = defaultBarWidth
		if barW > availForBar-2 {
			barW = availForBar - 2
		}
		if barW < 1 {
			barW = 0
			widths[barIdx] = 0
		} else {
			widths[barIdx] = barW
		}
	}

	// Total content width of one line, and the set of rendered columns.
	var renderCols []int
	ruleWidth := 0
	if barW > 0 {
		renderCols = allCols(len(t.cols))
		ruleWidth = fixedSum + 2*(len(t.cols)-1) + barW
	} else {
		renderCols = colsExcept(barIdx, len(t.cols))
		ruleWidth = fixedSum + 2*(len(renderCols)-1)
	}
	if ruleWidth > width {
		return "", fmt.Errorf("the table needs %d cells but only %d are available", ruleWidth, width)
	}

	// Bar cells know their final width now.
	for r, row := range disp {
		if len(row) == 1 && row[0] == ruleMarker || barIdx < 0 {
			continue
		}
		rendered, err := t.renderBarCell(r, barIdx, barW, utf8)
		if err != nil {
			return "", fmt.Errorf("row %d, bar column: %w", r+1, err)
		}
		row[barIdx] = rendered
	}

	var b strings.Builder
	ruleRunes := "─"
	if !utf8 {
		ruleRunes = "-"
	}
	for _, row := range disp {
		if len(row) == 1 && row[0] == ruleMarker {
			b.WriteString(strings.Repeat(ruleRunes, ruleWidth))
			b.WriteByte('\n')
			continue
		}
		line := ""
		for _, c := range renderCols {
			piece := row[c]
			if c != renderCols[0] {
				line += "  "
			}
			if used := stringWidth(piece); used < widths[c] {
				if t.cols[c].Numeric {
					line += strings.Repeat(" ", widths[c]-used) + piece
				} else {
					line += piece + strings.Repeat(" ", widths[c]-used)
				}
			} else {
				line += piece
			}
		}
		b.WriteString(strings.TrimRight(line, " "))
		b.WriteByte('\n')
	}
	return b.String(), nil
}

// renderBarCell renders the raw bar cell of row r in bar column barIdx at
// the final bar width, scaled to the maximum of that column's own cells.
// A column of nothing but gaps has no maximum: its cells stay gaps.
func (t *Table) renderBarCell(r, barIdx, barW int, utf8 bool) (string, error) {
	raw := t.rows[r][barIdx]
	if raw == missingCell {
		return "", nil
	}
	max, err := t.barColumnMax(barIdx)
	if err != nil {
		return "", err
	}
	if max == missingCell {
		return "", nil
	}
	return BarCell(raw, max, barW, utf8)
}

// barColumnMax gathers the maximum raw value of a bar column, skipping the
// missing cells.
func (t *Table) barColumnMax(col int) (string, error) {
	found := false
	max := ""
	maxDec := decimal.Zero
	for _, row := range t.rows {
		if len(row) == 1 && row[0] == ruleMarker {
			continue
		}
		cell := strings.TrimSpace(row[col])
		if cell == "" || cell == missingCell {
			continue
		}
		value, err := rawDecimal(cell)
		if err != nil {
			return "", err
		}
		if !found {
			max, maxDec, found = cell, value, true
			continue
		}
		if value.Cmp(maxDec) > 0 {
			max, maxDec = cell, value
		}
	}
	if !found {
		return missingCell, nil
	}
	return max, nil
}

// displayCells formats every row's cells into display strings. Numeric cells
// go through FormatNumber with the column decimals and the unit; bar cells
// stay raw (they are rendered once the final bar width is known); rule rows
// pass through as markers.
func (t *Table) displayCells() ([][]string, error) {
	out := make([][]string, 0, len(t.rows))
	for r, row := range t.rows {
		if len(row) == 1 && row[0] == ruleMarker {
			out = append(out, []string{ruleMarker})
			continue
		}
		if len(row) != len(t.cols) {
			return nil, fmt.Errorf("row %d carries %d cells for %d columns", r+1, len(row), len(t.cols))
		}
		disp := make([]string, len(row))
		for c, cell := range row {
			col := t.cols[c]
			switch {
			case col.Numeric:
				if cell == missingCell {
					disp[c] = missingCell
					continue
				}
				v, err := FormatNumber(cell, col.Decimals)
				if err != nil {
					return nil, fmt.Errorf("row %d, column %q: %w", r+1, col.Title, err)
				}
				if col.Unit != "" {
					v += " " + col.Unit
				}
				disp[c] = v
			case col.Bar:
				disp[c] = cell // raw; replaced once the width is known
			default:
				disp[c] = cell
			}
		}
		out = append(out, disp)
	}
	return out, nil
}

// allCols returns the column indexes in order.
func allCols(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// colsExcept returns the column indexes except skip (the dropped bar column).
func colsExcept(skip, n int) []int {
	out := allCols(n)
	kept := make([]int, 0, n)
	for _, c := range out {
		if c != skip {
			kept = append(kept, c)
		}
	}
	return kept
}

// rawDecimal returns the exact decimal value of a raw contract cell; the
// caller already validated it, so a parse failure mean a value of zero
// rather than a panic inside the comparison of a rendered row.
// rawDecimal parses a decimal contract string (P-09) and reports the failure
// instead of returning a zero that would silently taint a sum or a bar scale.
func rawDecimal(raw string) (decimal.Decimal, error) {
	d, err := decimal.NewFromString(strings.TrimSpace(raw))
	if err != nil {
		return decimal.Zero, fmt.Errorf("%q is not a decimal: %w", raw, err)
	}
	return d, nil
}
