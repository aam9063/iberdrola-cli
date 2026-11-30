//go:build ignore

// BAD EXAMPLE for the pure-model-tariff rule (docs/ARRANQUE.md 8.2):
// internal/tariff must not import os and must not see a clock — time values
// come in from callers so every tariff computation is reproducible and
// testable against testdata/tariff reference cases.
package tariff

import (
	"os"
	"time"
)

// osImportBreaksTheRule reads the environment from the tariff engine.
func osImportBreaksTheRule(name string) string {
	return os.Getenv(name) // os reaches outside the pure computation
}

// nowBreaksTheRule invents the current instant instead of receiving it.
func nowBreaksTheRule() time.Time {
	return time.Now() // a clock inside tariff breaks reproducibility
}
