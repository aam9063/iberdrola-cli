package cli

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// TestEveryRenderFitsItsWidth pins the hard width rule (AGENTS.md 5.1,
// ARRANQUE 5.2): render the samples from 40 to 140 columns in every mode and
// fail if any line exceeds the width, measured in cells with
// ansi.StringWidth.
func TestEveryRenderFitsItsWidth(t *testing.T) {
	for width := 40; width <= 140; width++ {
		for _, tc := range []struct {
			name   string
			render func() (string, error)
		}{
			{"day-utf8", func() (string, error) { return renderDailyGolden(width, false, true) }},
			{"day-ascii", func() (string, error) { return renderDailyGolden(width, false, false) }},
			{"day-utf8-color", func() (string, error) { return renderDailyGolden(width, true, true) }},
			{"hour-utf8", func() (string, error) { return renderHourGolden(width, false, true) }},
			{"hour-ascii", func() (string, error) { return renderHourGolden(width, false, false) }},
			{"hour-utf8-color", func() (string, error) { return renderHourGolden(width, true, true) }},
		} {
			got, err := tc.render()
			if err != nil {
				t.Fatalf("%s at %d columns: %v", tc.name, width, err)
			}
			for i, line := range strings.Split(strings.TrimSuffix(got, "\n"), "\n") {
				if w := ansi.StringWidth(line); w > width {
					t.Errorf("%s at width %d: line %d is %d cells wide: %q", tc.name, width, i+1, w, line)
				}
			}
		}
	}
}

// TestLayoutSwitchesAt60 pins the narrow rule of ARRANQUE 5.2: below 60
// columns the day sample renders vertical cards (labelled fields), never a
// squeezed table.
func TestLayoutSwitchesAt60(t *testing.T) {
	wide, err := renderDailyGolden(60, false, true)
	if err != nil {
		t.Fatalf("day at 60: %v", err)
	}
	narrow, err := renderDailyGolden(59, false, true)
	if err != nil {
		t.Fatalf("day at 59: %v", err)
	}
	if strcmpEqual(wide, narrow) {
		t.Fatal("the layout must change below 60 columns")
	}
	if !strings.Contains(narrow, "punta") || !strings.Contains(narrow, "valle") {
		t.Errorf("the card layout must label its fields:\n%s", narrow)
	}
}

func strcmpEqual(a, b string) bool { return a == b }
