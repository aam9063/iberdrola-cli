//go:build ignore

// BAD EXAMPLE for the keyring-only-auth rule (AGENTS.md 5.1): the keyring
// may be touched by internal/auth only; a presentation package must ask auth
// for a session, never the OS credential store itself.
package cli

import "github.com/zalando/go-keyring"

// setBreaksTheRule writes the credential store straight from the CLI layer.
func setBreaksTheRule(secret string) error {
	return keyring.Set("iberdrola", "session", secret) // only internal/auth may do this
}
