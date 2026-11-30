package auth

import (
	"errors"
	"fmt"

	"github.com/aam9063/iberdrola-cli/internal/output"
)

// Internal type aliases of the output taxonomy (docs/ARRANQUE.md §6.3), so
// every user-facing error this package returns is typed the way commands
// must render it. Messages are in English (AGENTS.md §6.4: program error
// messages); the command layer owns the Spanish wording at render time.
const (
	outputTypeUsage        = output.TypeUsage
	outputTypeInternal     = output.TypeInternal
	outputTypeAuthRequired = output.TypeAuthRequired
	outputTypeAuthFailed   = output.TypeAuthFailed
)

// ErrNoCredential is the sentinel a caller can test with errors.Is when a
// source simply has no credential stored. It always arrives wrapped in a
// typed error, never bare.
var ErrNoCredential = errors.New("auth: no credential stored")

// typedError couples an output taxonomy error with the cause chain the
// taxonomy should keep (errors.Is/As arrive at the sentinel and at backend
// causes through Unwrap). Its message is built through Redact at
// construction, so nothing a backend ever echoed comes out verbatim.
type typedError struct {
	taxonomy *output.Error
	cause    error
}

// Error returns the redacted, user-visible message.
func (e *typedError) Error() string {
	if e.taxonomy == nil {
		return redactedPlaceholder
	}
	return e.taxonomy.Error()
}

// Unwrap exposes the taxonomy error (errors.As(*output.Error) lands on it for
// exit codes and the JSON envelope) and the cause chain, skipping nils.
func (e *typedError) Unwrap() []error {
	chain := make([]error, 0, 2)
	if e.taxonomy != nil {
		chain = append(chain, e.taxonomy)
	}
	if e.cause != nil {
		chain = append(chain, e.cause)
	}
	return chain
}

// newTyped builds a typed error whose message is redacted. cause may be nil.
func newTyped(cause error, errType, format string, args ...any) *typedError {
	msg := Redact(fmt.Sprintf(format, args...))
	return &typedError{
		taxonomy: output.NewError(errType, msg),
		cause:    cause,
	}
}

// noCredentialError is the typed missing-credential error a caller also sees
// through errors.Is(ErrNoCredential): the user has not logged in to that
// source, and the fix is the login command (part 2 of AUTH-01).
func noCredentialError(source string) *typedError {
	return newTyped(ErrNoCredential, outputTypeAuthRequired,
		"auth: no credentials stored for %s; run iberdrola login %s", source, source)
}

// backendError maps a keyring backend failure to a typed error. The message
// carries the operation and source — never the credential — and the cause
// text inside it is redacted, because some backends echo request content.
func backendError(op, source string, err error) *typedError {
	if errors.Is(err, errDataTooBig) {
		return newTyped(err, outputTypeAuthFailed,
			"auth: the %s credential is too large to store in the system keyring", source)
	}
	return newTyped(err, outputTypeAuthRequired,
		"auth: the system keyring is not available (%s the %s credential: %s); "+
			"run iberdrola doctor for details", op, source, err)
}
