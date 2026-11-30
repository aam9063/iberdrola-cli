package output

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Error types of the taxonomy in docs/ARRANQUE.md 6.3. These are contract
// codes an agent keys on: never rename them without a schema_version bump.
const (
	TypeInternal             = "internal"
	TypeUsage                = "usage"
	TypeSourceUnsupported    = "source_unsupported"
	TypeCancelled            = "cancelled"
	TypeConfirmationRequired = "confirmation_required"
	TypeAuthRequired         = "auth_required"
	TypeAuthFailed           = "auth_failed"
	TypeProfileInsufficient  = "profile_insufficient"
	TypeSecondFactorRequired = "second_factor_required"
	TypeNotFound             = "not_found"
	TypeDataNotAvailable     = "data_not_available"
	TypeUpstreamUnavailable  = "upstream_unavailable"
	TypeRateLimited          = "rate_limited"
	TypeBlocked              = "blocked"
	TypeNetwork              = "network"
	TypeAPIChanged           = "api_changed"
)

// Process exit codes (ARRANQUE 6.3). Zero also means success with warnings or
// partial data: the agent reads warnings and meta.data_through instead.
const (
	ExitSuccess     ExitCode = 0
	ExitInternal    ExitCode = 1
	ExitUsage       ExitCode = 2
	ExitAuth        ExitCode = 3
	ExitNotFound    ExitCode = 4
	ExitUpstream    ExitCode = 5
	ExitNetwork     ExitCode = 6
	ExitAPIChanged  ExitCode = 7
	ExitInterrupted ExitCode = 130
)

// ExitCode is the process exit code a run ends with (ARRANQUE 6.3).
type ExitCode int

// exitCodeByType maps each error type of 6.3 to its exit code. An unlisted
// type maps to internal (1), never to an invented code.
var exitCodeByType = map[string]ExitCode{
	TypeInternal:             ExitInternal,
	TypeUsage:                ExitUsage,
	TypeSourceUnsupported:    ExitUsage,
	TypeCancelled:            ExitUsage,
	TypeConfirmationRequired: ExitUsage,
	TypeAuthRequired:         ExitAuth,
	TypeAuthFailed:           ExitAuth,
	TypeProfileInsufficient:  ExitAuth,
	TypeSecondFactorRequired: ExitAuth,
	TypeNotFound:             ExitNotFound,
	TypeDataNotAvailable:     ExitNotFound,
	TypeUpstreamUnavailable:  ExitUpstream,
	TypeRateLimited:          ExitUpstream,
	TypeBlocked:              ExitUpstream,
	TypeNetwork:              ExitNetwork,
	TypeAPIChanged:           ExitAPIChanged,
}

// ErrInterrupted marks a run stopped by the user (typically a SIGINT/ctrl-c).
// It carries exit code 130 and is not one of the typed source errors of 6.3.
var ErrInterrupted = errors.New("interrupted")

// WrapInterrupted wraps an inner context error with the interrupted sentinel
// so errors.Is still finds both.
func WrapInterrupted(inner error) error {
	if inner == nil {
		return ErrInterrupted
	}
	return fmt.Errorf("%w: %w", ErrInterrupted, inner)
}

// Error is the typed error of the taxonomy in 6.3. Message is the user
// visible text of the error: commands write it in Spanish (AGENTS.md 6.4);
// the type codes are contract values in English.
type Error struct {
	// Type is one of the taxonomy constants; left empty only for an
	// interrupted exit, which is not one of the typed source errors.
	Type     string `json:"type,omitempty"`
	Message  string `json:"message"`
	ExitCode int    `json:"exit_code"`
	// Source is "datadis" or "ide" when the error came from a source; a CLI
	// mistake has no source.
	Source string `json:"source,omitempty"`
}

// NewError builds a typed error; its exit code is the one the taxonomy of 6.3
// assigns to the type. An unknown type falls back to internal, so a future
// typo can never exit with an invented code.
func NewError(errType, message string) *Error {
	code, ok := exitCodeByType[errType]
	if !ok {
		code = ExitInternal
		errType = TypeInternal
	}
	return &Error{Type: errType, Message: message, ExitCode: int(code)}
}

// NewSourceError builds a typed error that came from a source (datadis or
// ide), so the envelope the agent reads names where to look.
func NewSourceError(errType, message, source string) *Error {
	err := NewError(errType, message)
	err.Source = source
	return err
}

// Error implements the error interface: the message is the user visible text.
func (e *Error) Error() string {
	return e.Message
}

// ExitCodeFor returns the exit code of ARRANQUE 6.3 for err: a typed Error
// carries its own, ErrInterrupted yields 130, and anything unexpected yields
// the internal code, never an invented one.
func ExitCodeFor(err error) ExitCode {
	var typed *Error
	switch {
	case errors.As(err, &typed):
		return ExitCode(typed.ExitCode)
	case errors.Is(err, ErrInterrupted):
		return ExitInterrupted
	default:
		return ExitInternal
	}
}

// WriteError writes the JSON error envelope of 6.3 to the given writer
// (stderr), exactly once and as one JSON line. Letting fmt report a write
// failure here can only panic a broken stderr: the returned error carries it.
func WriteError(w io.Writer, err error) error {
	env := errorEnvelope{Error: errorPayloadOf(err)}
	env.Error.ExitCode = int(ExitCodeFor(err))
	b, mErr := json.Marshal(env)
	if mErr != nil {
		return mErr
	}
	if _, wErr := w.Write(append(b, '\n')); wErr != nil {
		return wErr
	}
	return nil
}

// errorEnvelope is the wire shape of 6.3: {"error":{"type","message",
// "exit_code","source"}}.
type errorEnvelope struct {
	Error errorPayload `json:"error"`
}

// errorPayload holds one error for the wire. For an interrupted exit there is
// no source type (6.3 has no type for 130), so type and source may be empty.
type errorPayload struct {
	Type     string `json:"type,omitempty"`
	Message  string `json:"message"`
	ExitCode int    `json:"exit_code"`
	Source   string `json:"source,omitempty"`
}

// errorPayloadOf serialises err. A plain error raised anywhere unexpected
// stays typed internal (the envelope carries it with exit code 1);
// ErrInterrupted stays untyped with exit code 130.
func errorPayloadOf(err error) errorPayload {
	var typed *Error
	switch {
	case errors.As(err, &typed):
		return errorPayload{Type: typed.Type, Message: typed.Message, Source: typed.Source}
	case errors.Is(err, ErrInterrupted):
		return errorPayload{Message: err.Error()}
	default:
		return errorPayload{Type: TypeInternal, Message: err.Error()}
	}
}
