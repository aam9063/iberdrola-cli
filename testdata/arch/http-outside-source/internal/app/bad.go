//go:build ignore

// BAD EXAMPLE for the http-only-source rule (AGENTS.md 5.1: only
// internal/source/... may import net/http). internal/app is the query door
// and must hold zero HTTP code; the import below must be rejected with the
// exact message the checker emits for this rule.
package app

import "net/http"

// fetchBreaksTheRule performs an HTTP GET from app, which only
// internal/source/... may ever do.
func fetchBreaksTheRule(url string) error {
	_, err := http.Get(url) //nolint:noctx // the violation itself
	return err
}
