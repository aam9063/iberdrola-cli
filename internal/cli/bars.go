package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// barRampUTF8 is the Unicode block ramp of the text bars (ARRANQUE 5.2),
// from the lowest block to the full block.
const barRampUTF8 = "▁▂▃▄▅▆▇█"

// barCharASCII is the fallback bar for a terminal without UTF-8.
const barCharASCII = '#'

// barLevelCount is the number of levels of the ramp.
const barLevelCount = 8

// missingCell is the raw-cell marker of a value the source does not carry.
const missingCell = "-"

// barLevels parses the decimal contract strings of a value and its scale
// maximum into a ramp level 0..7. max must be positive; a real zero renders
// at the lowest level, never as the gap of missing data.
func barLevels(value, max string) (int, error) {
	peak, err := decimal.NewFromString(max)
	if err != nil {
		return 0, fmt.Errorf("bar scale maximum needs a decimal, got %q: %w", max, err)
	}
	if peak.Sign() < 0 {
		return 0, errors.New("bar scale maximum cannot be negative")
	}
	if peak.Sign() == 0 {
		// A column where every value is zero (a home empty for a week, a day
		// recorded as 0.000): a real zero is the lowest level of the ramp, not
		// an error. A missing value never reaches here — the caller renders a
		// gap.
		return 0, nil
	}
	v, err := decimal.NewFromString(strings.TrimSpace(value))
	if err != nil {
		return 0, fmt.Errorf("bar value needs a decimal, got %q: %w", value, err)
	}
	ratio := v.Div(peak)
	if ratio.Sign() < 0 {
		ratio = decimal.Zero
	}
	if ratio.GreaterThan(decimal.NewFromInt(1)) {
		ratio = decimal.NewFromInt(1)
	}
	// Floor to the ramp level; a ratio of exactly 1 clamps below the index
	// of the last block.
	level := int(ratio.Mul(decimal.NewFromInt(int64(barLevelCount))).IntPart())
	if level >= barLevelCount {
		level = barLevelCount - 1
	}
	if level < 0 {
		level = 0
	}
	return level, nil
}

// BarLevel renders ONE bar character for a value scaled against max (both
// decimal contract strings): the ramp block in UTF-8, '#' in ASCII. A
// missing value ("-") is a gap — an empty cell, never a zero-length bar
// (ARRANQUE 5.2).
func BarLevel(value, max string, utf8 bool) (string, error) {
	if value == missingCell {
		return "", nil
	}
	level, err := barLevels(value, max)
	if err != nil {
		return "", err
	}
	if !utf8 {
		return string(barCharASCII), nil
	}
	return string(rampRune(level)), nil
}

// BarCell renders a bar column cell width wide. UTF-8 terminals draw the
// column as width repeats of the level block — the shape of the 5.2 example;
// ASCII terminals draw a proportional run of '#'. Missing data stays a gap
// in both alphabets.
func BarCell(value, max string, width int, utf8 bool) (string, error) {
	return barCell(value, max, width, utf8)
}

func barCell(value, max string, width int, utf8 bool) (string, error) {
	if width < 1 {
		return "", errors.New("bar width must be at least 1 cell")
	}
	if value == missingCell {
		return "", nil // the gap: an hour without data is never a bar
	}
	level, err := barLevels(value, max)
	if err != nil {
		return "", err
	}
	if !utf8 {
		peak, pErr := decimal.NewFromString(max)
		if pErr != nil {
			return "", fmt.Errorf("bar scale maximum needs a decimal, got %q: %w", max, pErr)
		}
		v, vErr := decimal.NewFromString(value)
		if vErr != nil {
			return "", fmt.Errorf("bar value needs a decimal, got %q: %w", value, vErr)
		}
		run := int(v.Div(peak).Mul(decimal.NewFromInt(int64(width))).IntPart())
		if run < 1 {
			run = 1
		}
		if run > width {
			run = width
		}
		return repeatRune(barCharASCII, run), nil
	}
	return repeatRune(rampRune(level), width), nil
}

func rampRune(level int) rune {
	runes := []rune(barRampUTF8)
	return runes[level]
}

func repeatRune(r rune, n int) string {
	out := make([]rune, n)
	for i := range out {
		out[i] = r
	}
	return string(out)
}
