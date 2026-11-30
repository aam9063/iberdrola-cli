package auth

import (
	"encoding/json"
	"strings"
	"time"
)

// Sources with credentials, keyed per source (docs/ARRANQUE.md §7). The
// literals match internal/config.SourceIDE ("ide") so callers can pass the
// config preference straight through; auth keeps its own copies so neither
// package depends on the other for constants.
const (
	SourceDatadis  = "datadis"
	SourceIDE      = "ide"
	SourceClientes = "clientes"
)

// knownSources is every source the package stores credentials for, the
// authoritative set for validation.
var knownSources = [3]string{SourceDatadis, SourceIDE, SourceClientes}

// Kind names the shape of a stored credential.
type Kind string

const (
	// KindPassword is a long-lived login credential: an account identifier
	// plus a password (Datadis, i-DE).
	KindPassword Kind = "password"
	// KindSession is an opaque session or token value the source handed us,
	// optionally with a known expiry (Iberdrola Clientes).
	KindSession Kind = "session"
)

// Secret wraps a credential value so it cannot ride out through printing.
// String and GoString are what every fmt verb and Go template lands on, and
// they never return the value (TestCredentialStringRedactsProvesNoValueInStructPrinting
// pins it): a prefix would already be a leak, because an offline attacker can
// confirm guesses against it.
type Secret string

// String implements fmt.Stringer with a placeholder, never the value.
func (s Secret) String() string { return redactedPlaceholder }

// GoString implements fmt.GoStringer with the same placeholder.
func (s Secret) GoString() string { return redactedPlaceholder }

// Credential is one stored authentication blob for one source (docs/ARRANQUE.md
// §7). It is serialised as a JSON blob into the keyring entry of that source.
type Credential struct {
	Source    string    `json:"source"`
	Kind      Kind      `json:"kind"`
	User      string    `json:"user,omitempty"`
	Password  Secret    `json:"password,omitempty"`
	Token     Secret    `json:"token,omitempty"`
	ExpiresAt time.Time `json:"expires_at"` // zero means "no expiry"
	StoredAt  time.Time `json:"stored_at"`
}

// ActiveSecret returns the credential's live value: the token for a session
// credential, the password otherwise. Source clients use it to authenticate.
func (c Credential) ActiveSecret() Secret {
	if c.Kind == KindSession {
		return c.Token
	}
	return c.Password
}

// looksExpired reports whether the credential carries an expiry in the past.
// Password credentials never expire; a session without a known expiry does
// not either (the source rejects it, that is how staleness is learned).
func (c Credential) looksExpired(now time.Time) bool {
	return !c.ExpiresAt.IsZero() && !now.Before(c.ExpiresAt)
}

// String renders the credential without any secret and without the User
// field: usernames carry personal data (an email address, a DNI), and a debug
// line is no place for them.
func (c Credential) String() string {
	return "auth.Credential{Source:" + quote(c.Source) + " Kind:" + quote(string(c.Kind)) +
		" StoredAt:" + quote(c.StoredAt.Format(time.RFC3339)) +
		" ExpiresAt:" + quote(c.ExpiresAt.Format(time.RFC3339)) + "}"
}

// GoString matches String so %#v is as safe as %v.
func (c Credential) GoString() string { return c.String() }

func quote(s string) string {
	const q = '"'
	return string(q) + s + string(q)
}

// Status is what the command layer reports for `auth status <source>`: that a
// credential exists, when it was stored and whether it looks expired — never
// the value itself, not even a prefix (a prefix is already a leak: it lets an
// offline attacker confirm guesses). There is no value field and no
// user field by construction, which no fix-up can undo.
type CredentialStatus struct {
	Source   string
	Exists   bool
	Kind     Kind
	StoredAt time.Time
	Expires  bool
}

// StorePassword stores a long-lived login credential for a source (the
// Datadis and i-DE shape: an account identifier plus a password).
func StorePassword(source, user, password string) error {
	return storeCredential(Credential{
		Source:   source,
		Kind:     KindPassword,
		User:     user,
		Password: Secret(password),
	})
}

// StoreSession stores a session or token value for a source. expiresAt may be
// zero when the source exposes no expiry.
func StoreSession(source, token string, expiresAt time.Time) error {
	return storeCredential(Credential{
		Source:    source,
		Kind:      KindSession,
		Token:     Secret(token),
		ExpiresAt: expiresAt,
	})
}

// MarshalJSON renders the credential WITHOUT its secret and without the user
// field, so json.Marshal on a Credential is always safe: a caller exporting one
// (--json, a log line, an MCP tool) cannot leak the value or the account name by
// accident. The keyring blob is written by marshalCredential, which uses a
// private type on purpose.
func (c Credential) MarshalJSON() ([]byte, error) {
	type publicCredential struct {
		Source    string    `json:"source"`
		Kind      Kind      `json:"kind"`
		HasSecret bool      `json:"has_secret"`
		ExpiresAt time.Time `json:"expires_at"`
		StoredAt  time.Time `json:"stored_at"`
	}
	return json.Marshal(publicCredential{
		Source:    c.Source,
		Kind:      c.Kind,
		HasSecret: strings.TrimSpace(string(c.ActiveSecret())) != "",
		ExpiresAt: c.ExpiresAt,
		StoredAt:  c.StoredAt,
	})
}

// validateLoaded rejects a blob that parsed as JSON but is not a usable
// credential for this key: a wrong source (two entries swapped by hand, or a
// writer bug) or a value too short to be protected. Treating it as missing
// would hide the corruption; treating it as valid would hand an empty secret to
// a source client.
func validateLoaded(source string, cred Credential) error {
	if cred.Source != source {
		return newTyped(nil, outputTypeInternal,
			"auth: the stored %s credential names source %q; run iberdrola login again", source, cred.Source)
	}
	if len(strings.TrimSpace(string(cred.ActiveSecret()))) < minSecretLen {
		return newTyped(nil, outputTypeInternal,
			"auth: the stored %s credential has no usable value; run iberdrola login again", source)
	}
	return nil
}

func storeCredential(cred Credential) error {
	if !isKnownSource(cred.Source) {
		return newTyped(nil, outputTypeUsage, "auth: unknown source %q; expected datadis, ide or clientes", cred.Source)
	}
	// The value must be short enough to mask. A credential this package cannot
	// protect from being printed is not a credential it is willing to keep, so
	// the floor is a hard rule here and not a property of the registry.
	if len(strings.TrimSpace(string(cred.ActiveSecret()))) < minSecretLen {
		return newTyped(nil, outputTypeUsage,
			"auth: the %s credential is too short: at least %d characters are required", cred.Source, minSecretLen)
	}
	if cred.Kind == KindPassword && strings.TrimSpace(cred.User) == "" {
		return newTyped(nil, outputTypeUsage, "auth: the %s account name cannot be empty", cred.Source)
	}
	cred.StoredAt = time.Now().UTC()

	// The value just handled is registered for redaction so any later error
	// or message that accidentally quotes it is scrubbed (P-06).
	RegisterSecret(string(cred.ActiveSecret()))

	blob, err := marshalCredential(cred)
	if err != nil {
		return newTyped(err, outputTypeInternal, "auth: cannot serialise the %s credential", cred.Source)
	}
	if err := activeStore.Set(keyringService, cred.Source, blob); err != nil {
		return backendError("store", cred.Source, err)
	}
	return nil
}

// Load returns the stored credential for a source. Source clients call it to
// authenticate; the caller holds the Secret value only in memory.
func Load(source string) (Credential, error) {
	if !isKnownSource(source) {
		return Credential{}, newTyped(nil, outputTypeUsage, "auth: unknown source %q; expected datadis, ide or clientes", source)
	}
	blob, err := activeStore.Get(keyringService, source)
	if err != nil {
		if isBackendNotFound(err) {
			return Credential{}, noCredentialError(source)
		}
		return Credential{}, backendError("load", source, err)
	}
	cred, err := unmarshalCredential(blob)
	if err != nil {
		return Credential{}, newTyped(err, outputTypeInternal,
			"auth: the stored %s credential is corrupt; run iberdrola login again", source)
	}
	// Register the value the moment it is read, not only when it is written:
	// in a fresh process (login in one run, consume in the next) the stored
	// credential is the only place the value comes from, and an error message
	// quoting it would otherwise escape redaction entirely.
	if err := validateLoaded(source, cred); err != nil {
		return Credential{}, err
	}
	RegisterSecret(string(cred.ActiveSecret()))
	return cred, nil
}

// Status reports whether a credential exists for a source, when it was stored
// and whether it looks expired — without ever exposing the value.
func Status(source string) (CredentialStatus, error) {
	return StatusAt(source, time.Now())
}

// StatusAt is Status with an injected clock, so the expiry boundary (a
// credential that expires exactly now) can be tested without sleeping.
func StatusAt(source string, now time.Time) (CredentialStatus, error) {
	if !isKnownSource(source) {
		return CredentialStatus{}, newTyped(nil, outputTypeUsage, "auth: unknown source %q; expected datadis, ide or clientes", source)
	}
	blob, err := activeStore.Get(keyringService, source)
	if err != nil {
		if isBackendNotFound(err) {
			return CredentialStatus{Source: source}, nil
		}
		return CredentialStatus{}, backendError("status", source, err)
	}
	cred, err := unmarshalCredential(blob)
	if err != nil {
		return CredentialStatus{}, newTyped(err, outputTypeInternal,
			"auth: the stored %s credential is corrupt; run iberdrola login again", source)
	}
	if err := validateLoaded(source, cred); err != nil {
		return CredentialStatus{}, err
	}
	RegisterSecret(string(cred.ActiveSecret()))
	return CredentialStatus{
		Source:   cred.Source,
		Exists:   true,
		Kind:     cred.Kind,
		StoredAt: cred.StoredAt,
		Expires:  cred.looksExpired(now),
	}, nil
}

// Logout removes the credential of a source. Logging out when no credential
// is stored succeeds: the end state the caller asked for is already true.
func Logout(source string) error {
	if !isKnownSource(source) {
		return newTyped(nil, outputTypeUsage, "auth: unknown source %q; expected datadis, ide or clientes", source)
	}
	err := activeStore.Delete(keyringService, source)
	if err != nil && !isBackendNotFound(err) {
		return backendError("logout", source, err)
	}
	return nil
}

func isKnownSource(s string) bool {
	for _, known := range knownSources {
		if s == known {
			return true
		}
	}
	return false
}
