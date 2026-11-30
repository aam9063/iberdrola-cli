package auth

import (
	"encoding/json"
	"errors"
	"time"

	keyring "github.com/zalando/go-keyring"
)

// keyringService is the keyring entry namespace of this CLI: every source is
// stored as one entry (user) inside one service.
const keyringService = "iberdrola-cli"

// errDataTooBig aliases the backend error for an oversized secret so the
// mapping in errors.go stays testable without importing the library there.
var errDataTooBig = keyring.ErrSetDataTooBig

// tokenStore is the storage contract behind the keyring abstraction: the
// whole package talks to it, never to the library, so tests run entirely on
// the fake in keyring_test.go and no test ever reaches a real keychain
// (docs/ARRANQUE.md §9). The Linux CI case is covered by behavior: when the
// backend cannot reach Secret Service, every exported operation above
// returns a clean typed error, not a panic or a hang.
type tokenStore interface {
	Get(service, user string) (string, error)
	Set(service, user, secret string) error
	Delete(service, user string) error
}

// goKeyring adapts github.com/zalando/go-keyring (ADR 0004: pure Go with
// CGO_ENABLED=0 on Linux, macOS and Windows) to tokenStore. Redirecting
// through the adapter is what keeps the import of the keyring library inside
// this single type (AGENTS.md §5.1).
type goKeyring struct{}

func (goKeyring) Get(service, user string) (string, error) {
	return keyring.Get(service, user)
}

func (goKeyring) Set(service, user, secret string) error {
	return keyring.Set(service, user, secret)
}

func (goKeyring) Delete(service, user string) error {
	return keyring.Delete(service, user)
}

// isBackendNotFound reports whether the backend says the entry simply does
// not exist (as opposed to an unavailable keyring).
func isBackendNotFound(err error) bool {
	return errors.Is(err, keyring.ErrNotFound)
}

// activeStore is the store the API talks to. The real adapter is the default;
// tests substitute the fake before each test and restore it after
// (resetStoreForTest), so nothing here ever runs against a live keychain.
var activeStore tokenStore = goKeyring{}

// credentialBlob is the on-disk shape of a credential in the keyring: the only
// serialisation that carries the live secret. It is deliberately a private type
// so that json.Marshal(Credential) can never be the path that writes or prints
// a value.
type credentialBlob struct {
	Source    string    `json:"source"`
	Kind      Kind      `json:"kind"`
	User      string    `json:"user,omitempty"`
	Password  Secret    `json:"password,omitempty"`
	Token     Secret    `json:"token,omitempty"`
	ExpiresAt time.Time `json:"expires_at"`
	StoredAt  time.Time `json:"stored_at"`
}

// marshalCredential serialises the JSON blob stored under a source. The blob
// shape is the contract of docs/ARRANQUE.md §7: one keyring entry per source
// holding source, kind, user, secret and timestamps. It is the ONLY writer of a
// live secret, and it writes to the keyring, never to a stream.
func marshalCredential(cred Credential) (string, error) {
	// The conversion is the point: credentialBlob has no MarshalJSON, so this
	// is the only path that writes a live secret.
	b, err := json.Marshal(credentialBlob(cred))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// unmarshalCredential parses a stored blob. A malformed blob is a corruption,
// not a missing credential: it is an internal error and the caller is told to
// log in again.
func unmarshalCredential(blob string) (Credential, error) {
	var cred Credential
	return cred, json.Unmarshal([]byte(blob), &cred)
}
