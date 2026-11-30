package cli

import (
	"strings"

	"github.com/aam9063/iberdrola-cli/internal/auth"
)

// renderAuthStatus renders the legible `auth status` output (AUTH-01 part
// 2): a table at 60 columns or wider, vertical cards below it, closed by the
// muted note and the non-affiliation notice. The data arrives as
// auth.CredentialStatus values — no value field exists on them by
// construction, so the render cannot show a secret (P-06), and the times
// arrive as values: nothing here reads a clock.
func renderAuthStatus(statuses []auth.CredentialStatus, width int, p Palette, utf8 bool) (string, error) {
	heading := "Credenciales · llavero del sistema"
	if !utf8 {
		heading = toASCII(heading)
	}
	var b strings.Builder
	b.WriteString(strings.Join(headingLines(heading, "", width, p), "\n") + "\n\n")

	var body string
	var err error
	if width < 60 {
		body = renderAuthCards(statuses, width, p, utf8)
	} else {
		body, err = renderAuthTable(statuses, width, p, utf8)
	}
	if err != nil {
		return "", err
	}
	b.WriteString(body + "\n")

	note := "El valor de cada credencial nunca se muestra (ni un prefijo)."
	if !utf8 {
		note = toASCII(note)
	}
	for _, line := range wrap(note, width) {
		b.WriteString(p.Muted(line) + "\n")
	}
	for _, line := range wrap(notice(utf8), width) {
		b.WriteString(p.Muted(line) + "\n")
	}
	return b.String(), nil
}

// notice is the non-affiliation closing line of every render (ARRANQUE 2.6).
func notice(utf8 bool) string {
	if utf8 {
		return noticeText
	}
	return toASCII(noticeText)
}

// renderAuthTable lays the sources out with the generic table: the columns
// fit at 60 cells (58 at the widest), so no bar or shrink is needed.
func renderAuthTable(statuses []auth.CredentialStatus, width int, p Palette, utf8 bool) (string, error) {
	tab := NewTable(
		Column{Title: "Fuente"},
		Column{Title: "Credencial"},
		Column{Title: "Tipo"},
		Column{Title: "Guardada"},
		Column{Title: "Caducada"},
	)
	for _, st := range statuses {
		// The table uses the short label of Iberdrola Clientes so the five
		// columns stay within the 60-cell floor of the table layout (the
		// widest row needs 58 cells); the cards keep the full name.
		label := sourceLabel(st.Source)
		if st.Source == auth.SourceClientes {
			label = "Clientes"
		}
		// Every cell, not only the label: an ISO-8859-1 terminal must not
		// receive UTF-8 (AGENTS.md 5.1, "golden ... UTF-8 y ASCII"). The cells
		// carry accented words and the em dash.
		cells := []string{label, presenceCell(st), kindCell(st.Kind, utf8), storedCell(st, utf8), expiredCell(st, utf8)}
		if !utf8 {
			for i := range cells {
				cells[i] = toASCII(cells[i])
			}
		}
		tab.AddRow(cells...)
	}
	return tab.Render(width, p, utf8)
}

// renderAuthCards is the sub-60-column layout: one card per source, the
// fields labelled, wrapped to the width (ARRANQUE 5.2). A source without a
// credential gets only the existence line: no invented dates (P-04).
func renderAuthCards(statuses []auth.CredentialStatus, width int, p Palette, utf8 bool) string {
	var b strings.Builder
	for i, st := range statuses {
		if i > 0 {
			b.WriteString("\n")
		}
		label := sourceLabel(st.Source)
		if !utf8 {
			label = toASCII(label)
		}
		b.WriteString(p.Heading(label) + "\n")

		lines := []string{"credencial: " + presenceCell(st)}
		if st.Exists {
			lines = append(lines,
				"tipo: "+kindCell(st.Kind, utf8),
				"guardada: "+storedCell(st, utf8),
				"caducada: "+expiredCell(st, utf8))
		}
		for _, line := range lines {
			if !utf8 {
				line = toASCII(line)
			}
			for _, wrapped := range wrap(line, width-2) {
				b.WriteString("  " + wrapped + "\n")
			}
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// presenceCell answers whether a credential exists, in Spanish.
func presenceCell(st auth.CredentialStatus) string {
	if st.Exists {
		return "sí"
	}
	return "no"
}

// kindCell renders the kind in Spanish; an unknown kind falls through
// as-is so a future value shows up honestly (P-04).
func kindCell(kind auth.Kind, utf8 bool) string {
	switch kind {
	case auth.KindPassword:
		return "contraseña"
	case auth.KindSession:
		return "sesión"
	default:
		return string(kind)
	}
}

// storedCell renders the Madrid clock of the stored instant; a status
// without a stored instant (nothing stored) is a gap, never a zero (P-04).
func storedCell(st auth.CredentialStatus, utf8 bool) string {
	if st.StoredAt.IsZero() {
		return "—"
	}
	return FormatShortDate(st.StoredAt, utf8)
}

// expiredCell answers whether the credential looks expired to internal/auth.
// A password credential never expires; a session without a known expiry is
// not expired either (the source rejects it, and that is how staleness is
// learned) — the render says "no", which is what Status reports.
func expiredCell(st auth.CredentialStatus, utf8 bool) string {
	if !st.Exists {
		return "—"
	}
	if st.Expires {
		return "sí"
	}
	return "no"
}
