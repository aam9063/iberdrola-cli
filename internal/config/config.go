package config

import (
	"fmt"
	"regexp"
	"strings"
)

// Source values accepted in the [top-level] source preference (docs/ARRANQUE.md
// §7, D-03). Datadis is the default: it covers the sector and every
// distribuidora, while i-DE stays as an alternative and for instant readings.
const (
	SourceDatadis = "datadis"
	SourceIDE     = "ide"
)

// Config is the whole iberdrola-cli configuration (docs/ARRANQUE.md §7).
//
// It deliberately holds only what the documento names and what CORE-02 can
// justify: the source preference (D-03) and the supply aliases. Notification
// sinks and notification thresholds are named by §7 but have no consumer
// until internal/watch exists (WATCH-01); modelling them now would invent
// fields nobody reads. That extension is deferred with its justification in
// docs/adr/0003-config-xdg.md.
type Config struct {
	// Source is the preferred source for consumption queries: "datadis"
	// (D-03's default) or "ide". --source still forces one per call.
	Source string `toml:"source"`
	// Aliases maps an alias the user types (a safe identifier, e.g. "casa")
	// to a supply identifier. No consumer exists yet (first command is SRC-01
	// area), but the §7 row lists them and validation stays minimal: keys are
	// safe identifiers and values are non-empty.
	Aliases map[string]string `toml:"aliases"`
}

// aliasKeyPattern matches a safe alias key: a TOML bare key that cannot read
// as a path or shell fragment, 1-64 characters, starting with a letter or
// digit. It guards the keys the config file itself accepts, so a loaded file
// can always round-trip.
var aliasKeyPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// Default returns the compiled configuration with D-03's source preference
// (Datadis first) and no aliases. It is the base Load merges a file over, so
// the out-of-the-box tool needs no config file.
func Default() *Config {
	return &Config{
		Source:  SourceDatadis,
		Aliases: map[string]string{},
	}
}

// Validate reports every rule violation of the configuration at once: an
// unknown source preference (empty is not accepted; start from Default, which
// carries D-03), unsafe alias keys and empty alias values. Its rules are the
// only ones the documento names for the settings CORE-02 covers; no rule is
// invented for sections without a consumer.
func (c *Config) Validate() error {
	var problems []string

	switch c.Source {
	case SourceDatadis, SourceIDE:
	default:
		problems = append(problems, fmt.Sprintf("source %q is not accepted: want %q or %q", c.Source, SourceDatadis, SourceIDE))
	}

	for key, value := range c.Aliases {
		if !aliasKeyPattern.MatchString(key) {
			problems = append(problems, fmt.Sprintf("alias key %q is not a safe identifier: use 1-64 letters, digits, dots, hyphens or underscores, starting with a letter or digit", key))
		}
		if strings.TrimSpace(value) == "" {
			problems = append(problems, fmt.Sprintf("alias %q has an empty value", key))
		}
	}

	return joinProblems(problems)
}

// joinProblems joins zero or more problems into one error, so a single pass
// reports every mistake.
func joinProblems(problems []string) error {
	switch len(problems) {
	case 0:
		return nil
	case 1:
		return fmt.Errorf("%s", problems[0])
	default:
		return fmt.Errorf("%s (and %d more rule violations)", problems[0], len(problems)-1)
	}
}
