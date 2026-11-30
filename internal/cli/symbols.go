package cli

// Status symbols with text, never colour alone (ARRANQUE 5.2): "● real",
// "◌ estimado", "· sin dato". The ASCII fallback keeps the text and swaps
// the glyph. An unknown status falls through as-is so a future source value
// shows up honestly instead of being labelled.
const (
	StatusReal      = "real"
	StatusEstimated = "estimated"
	StatusMissing   = "missing"
)

// StatusSymbol returns the glyph alone for a status value.
func StatusSymbol(status string, utf8 bool) string {
	switch status {
	case StatusReal:
		if utf8 {
			return "●"
		}
		return "*"
	case StatusEstimated:
		if utf8 {
			return "◌"
		}
		return "o"
	case StatusMissing:
		if utf8 {
			return "·"
		}
		return "."
	default:
		return "?"
	}
}

// StatusLabel returns the Spanish text alone for a status value. A missing
// hour/period reads "sin dato" — a gap, never a zero.
func StatusLabel(status string, utf8 bool) string {
	switch status {
	case StatusReal:
		return "real"
	case StatusEstimated:
		return "estimado"
	case StatusMissing:
		return "sin dato"
	default:
		return status
	}
}

// StatusCell renders "symbol label" with the palette hue for the status.
// The text never comes out: colour alone never carries the meaning.
func StatusCell(status string, utf8 bool, p Palette) string {
	glyph, label := StatusSymbol(status, utf8), StatusLabel(status, utf8)
	switch status {
	case StatusReal:
		return p.Real(glyph) + " " + label
	case StatusEstimated:
		return p.Estimated(glyph) + " " + label
	case StatusMissing:
		return p.Missing(glyph) + " " + label
	default:
		return glyph + " " + label
	}
}
