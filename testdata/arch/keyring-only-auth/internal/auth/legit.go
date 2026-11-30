//go:build ignore

// LEGITIMATE counterpart inside the same fixture tree: internal/auth is the
// only package allowed to import a keyring library, so this file must
// produce no finding.
package auth

import "github.com/zalando/go-keyring"

// SaveSession is the sanctioned keyring writer of the stack.
func SaveSession(secret string) error {
	return keyring.Set("iberdrola", "session", secret)
}
