package cli

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// wrap breaks s into lines of at most width cells, breaking on spaces and
// hard-splitting a word longer than width. Colour codes cannot appear in s:
// callers colourize each produced line afterwards (see provenance). An empty
// string renders as one empty line.
func wrap(s string, width int) []string {
	if strings.TrimSpace(s) == "" {
		return []string{""}
	}
	if width < 1 {
		width = 1
	}
	var lines []string
	for _, paragraph := range strings.Split(s, "\n") {
		words := strings.Fields(paragraph)
		if len(words) == 0 {
			lines = append(lines, "")
			continue
		}
		current := ""
		for _, word := range words {
			candidate := word
			if current != "" {
				candidate = current + " " + word
			}
			if stringWidth(candidate) <= width {
				current = candidate
				continue
			}
			if current != "" {
				lines = append(lines, current)
			}
			// A single word longer than the width is hard-split in cells.
			for stringWidth(word) > width {
				head, tail := splitAtWidth(word, width)
				lines = append(lines, head)
				word = tail
			}
			current = word
		}
		if current != "" {
			lines = append(lines, current)
		}
	}
	return lines
}

// splitAtWidth cuts s at the widest prefix of at most width cells and the
// rest.
func splitAtWidth(s string, width int) (head, tail string) {
	runes := []rune(s)
	for i := 1; i <= len(runes); i++ {
		if stringWidth(string(runes[:i])) > width {
			return string(runes[:i-1]), string(runes[i-1:])
		}
	}
	return s, ""
}

// stringWidth measures s in terminal cells (the cell rule of AGENTS.md 5.1
// and ARRANQUE 5.2): the width ansi.StringWidth reports, so ANSI colour
// sequences and wide runes never count as more or fewer cells than they use.
func stringWidth(s string) int {
	return ansi.StringWidth(s)
}
