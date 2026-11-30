package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/aam9063/iberdrola-cli/internal/auth"
	"github.com/charmbracelet/x/ansi"
)

// The fixed fixture data of the auth status render: no render code reads a
// clock, the timestamps arrive as values, and no credential value ever takes
// part in the fixture (P-06): the render sees only CredentialStatus.
var authFixtureStored = []auth.CredentialStatus{
	{
		Source: auth.SourceDatadis, Exists: true, Kind: auth.KindPassword,
		StoredAt: time.Date(2026, 11, 28, 17, 40, 0, 0, Madrid()),
	},
	{
		Source: auth.SourceIDE, Exists: true, Kind: auth.KindSession,
		StoredAt: time.Date(2026, 11, 20, 9, 15, 0, 0, Madrid()),
	},
	{
		Source: auth.SourceClientes, Exists: true, Kind: auth.KindSession,
		StoredAt: time.Date(2026, 11, 10, 13, 22, 0, 0, Madrid()), Expires: true,
	},
}

func renderAuthStatusGolden(width int, color, utf8 bool) (string, error) {
	return renderAuthStatus(authFixtureStored, width, Palette{Color: color}, utf8)
}

// TestGoldenAuthStatusPinsTheTable pins the status render of AUTH-01 part 2
// at 100 and 60 columns (ARRANQUE 5.2: golden of each legible render), UTF-8
// and ASCII, with and without colour. Below 60 the vertical cards take over,
// also pinned at 50 columns.
func TestGoldenAuthStatusPinsTheTable(t *testing.T) {
	cases := []struct {
		name        string
		width       int
		color, utf8 bool
	}{
		{"auth-status-100-utf8-color", 100, true, true},
		{"auth-status-100-utf8-nocolor", 100, false, true},
		{"auth-status-100-ascii-color", 100, true, false},
		{"auth-status-100-ascii-nocolor", 100, false, false},
		{"auth-status-60-utf8-color", 60, true, true},
		{"auth-status-60-utf8-nocolor", 60, false, true},
		{"auth-status-60-ascii-color", 60, true, false},
		{"auth-status-60-ascii-nocolor", 60, false, false},
		{"auth-status-50-utf8-nocolor", 50, false, true},
	}
	for _, tc := range cases {
		got, err := renderAuthStatusGolden(tc.width, tc.color, tc.utf8)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if !strings.Contains(got, "no afiliado") {
			t.Errorf("%s must close with the non-affiliation notice:\n%s", tc.name, got)
		}
		checkGolden(t, tc.name, got)
	}
}

// TestAuthStatusRenderNeverExceedsTheWidth pins the hard width rule of
// AGENTS.md 5.1 for the new render: from 40 to 140 columns, in both
// alphabets, every line fits in cells.
func TestAuthStatusRenderNeverExceedsTheWidth(t *testing.T) {
	for width := 40; width <= 140; width++ {
		for _, utf8 := range []bool{true, false} {
			for _, color := range []bool{true, false} {
				got, err := renderAuthStatusGolden(width, color, utf8)
				if err != nil {
					t.Fatalf("width %d utf8=%v color=%v: %v", width, utf8, color, err)
				}
				for i, line := range strings.Split(strings.TrimSuffix(got, "\n"), "\n") {
					if w := ansi.StringWidth(line); w > width {
						t.Errorf("width %d utf8=%v color=%v line %d is %d cells: %q",
							width, utf8, color, i+1, w, line)
					}
				}
			}
		}
	}
}

// TestAuthStatusCardsBelowSixtyPinsTheVerticalLayout pins the sub-60 layout
// (ARRANQUE 5.2): one card per source, no table.
func TestAuthStatusCardsBelowSixtyPinsTheVerticalLayout(t *testing.T) {
	got, err := renderAuthStatusGolden(50, false, true)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(got, "credencial: sí") || !strings.Contains(got, "guardada:") {
		t.Errorf("the cards must carry labelled fields:\n%s", got)
	}
	if strings.Contains(got, "Fuente") {
		t.Errorf("below 60 columns there is no table:\n%s", got)
	}
}
