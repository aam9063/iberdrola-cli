package tariff

import (
	"fmt"
	"sync"
	"time"

	// tzdata embeds the timezone database in the binary as the FALLBACK: Go
	// still prefers the host's zoneinfo (or GOROOT's zip) when it exists, so
	// this is not "identical on every platform" but "identical when the host
	// cannot answer" — which is the case on the Windows build, with no
	// zoneinfo files, and on a machine with no tz database. The EU rules for
	// Madrid are stable across the range this project can see either way.
	// A blank import keeps the pure package clock-free (docs/ARRANQUE.md 8.2:
	// no time.Now, no os, no net/http).
	_ "time/tzdata"
)

// madridZone is the legal clock of both art. 7.3 territories: the Peninsula
// and the islands use Europe/Madrid, and Ceuta and Melilla share the same
// CET/CEST schedule, so one location covers both tables (docs/tarifas.md 1).
const madridZone = "Europe/Madrid"

var (
	madridOnce sync.Once
	madridLoc  *time.Location
	madridErr  error
)

// madridLocation returns Europe/Madrid, loaded once and lazily. With the
// embedded tzdata the load is deterministic on every host; any failure is
// surfaced as an error of the classification call, never as a panic.
func madridLocation() (*time.Location, error) {
	madridOnce.Do(func() {
		loc, err := time.LoadLocation(madridZone)
		if err != nil {
			madridErr = fmt.Errorf("loading timezone %s: %w", madridZone, err)
			return
		}
		madridLoc = loc
	})
	if madridErr != nil {
		return nil, madridErr
	}
	return madridLoc, nil
}
