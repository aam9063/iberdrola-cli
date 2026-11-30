// Package output renders the agent contract to the right streams: JSON
// responses and errors as single-line JSON, plain text, and diagnostics on
// stderr (docs/ARRANQUE.md 6.1, 6.3). It is the ONLY place that writes to
// stdout (AGENTS.md 5.1); the architecture test (ARCH-01) enforces that.
//
// Adapted from trafico-cli (github.com/aam9063/trafico-cli, commit 4e5d19d)
// internal/output: the Envelope/Write/Diag shape is kept, with the DGT
// attribution block replaced by the iberdrola meta block of 6.1 and a typed
// error taxonomy added (trafico keeps that in internal/errs; here the error
// envelope of 6.3 is owned by presentation, as the spec says).
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"time"
)

// SchemaVersion is the version of the output contract (ARRANQUE 6.1, P-09).
// Schema changes land in a dedicated PR with a schema_version bump.
const SchemaVersion = 1

// Meta is the metadata block every response carries (ARRANQUE 6.1): source,
// fetched_at, data_through, stale and the non-affiliation notice. Times are
// values passed by the caller; render and serialisation never read a clock.
type Meta struct {
	Source string `json:"source"`
	// FetchedAt is when the source was last consulted this run. Serialised
	// as RFC3339 with its original zone (Madrid offsets are kept).
	FetchedAt time.Time `json:"fetched_at"`
	// DataThrough is the last instant the source confirmed data is complete
	// for. Null when the source did not say (never invented).
	DataThrough *time.Time `json:"data_through"`
	Stale       bool       `json:"stale"`
	// NotAffiliated is always true: the project is independent and not
	// affiliated with Iberdrola, i-DE or Datadis (ARRANQUE 2.6).
	NotAffiliated bool `json:"not_affiliated"`
}

// NewMeta builds the meta block for data from source, consulted at fetchedAt,
// with data complete through dataThrough (nil when unknown) and the staleness
// flag already decided by the app layer.
func NewMeta(source string, fetchedAt time.Time, dataThrough *time.Time, stale bool) Meta {
	return Meta{
		Source:        source,
		FetchedAt:     fetchedAt,
		DataThrough:   dataThrough,
		Stale:         stale,
		NotAffiliated: true,
	}
}

// Envelope carries the fields every response shares (ARRANQUE 6.1). Commands
// embed it in their own response struct so schema_version and meta appear at
// top level next to the command payload.
type Envelope struct {
	SchemaVersion int  `json:"schema_version"`
	Meta          Meta `json:"meta"`
}

// NewEnvelope returns an envelope with schema_version pinned to SchemaVersion.
func NewEnvelope(meta Meta) Envelope {
	return Envelope{
		SchemaVersion: SchemaVersion,
		Meta:          meta,
	}
}

// Write emits exactly one JSON value: compact single-line JSON with a single
// trailing newline. The --json path of every command writes through here, so
// stdout ends up with one value and nothing else (P-01).
func Write(w io.Writer, v any) error {
	return json.NewEncoder(w).Encode(v)
}

// Plain writes verbatim text to w (the stdout writer callers pass). It owns
// the non-JSON stdout path: usage text, version output, human-readable
// renders handed over by internal/cli. Never used for diagnostics.
func Plain(w io.Writer, s string) error {
	_, err := io.WriteString(w, s)
	return err
}

// Diag writes a diagnostic line to w, which callers pass as os.Stderr, so
// diagnostics never touch the JSON on stdout (P-01).
func Diag(w io.Writer, format string, args ...any) {
	fmt.Fprintf(w, format+"\n", args...)
}
