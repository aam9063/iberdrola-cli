package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateErrorGolden = flag.Bool("update-error", false, "rewrite the error-envelope golden fixture")

// TestErrorEnvelopeGoldenPinsDoc pins the 6.3 example against the fixture in
// testdata/render/error-envelope.golden.json. It is the golden of the only
// JSON the error stream may carry.
func TestErrorEnvelopeGoldenPinsDoc(t *testing.T) {
	err := NewSourceError(TypeProfileInsufficient,
		"Tu usuario de i-DE es de perfil Consulta; para descargar datos hace falta el perfil Avanzado.",
		"ide")
	var buf bytes.Buffer
	if wErr := WriteError(&buf, err); wErr != nil {
		t.Fatalf("WriteError: %v", wErr)
	}
	path := filepath.Join("..", "..", "testdata", "render", "error-envelope.golden.json")
	if *updateErrorGolden {
		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			t.Fatalf("update %s: %v", path, err)
		}
		return
	}
	want, rErr := os.ReadFile(path)
	if rErr != nil {
		t.Fatalf("read fixture (run with -update-error once): %v", rErr)
	}
	if string(want) != buf.String() {
		t.Fatalf("error envelope does not match the golden fixture:\n got: %s\nwant: %s", buf.String(), want)
	}
}

// TestErrorEnvelopeShape pins ARRANQUE 6.3: the JSON error envelope of the
// documented example, written to the error stream, with source when it is
// known.
func TestErrorEnvelopeShape(t *testing.T) {
	err := NewSourceError(TypeProfileInsufficient,
		"Tu usuario de i-DE es de perfil Consulta; para descargar datos hace falta el perfil Avanzado.",
		"ide")
	var buf bytes.Buffer
	if wErr := WriteError(&buf, err); wErr != nil {
		t.Fatalf("WriteError: %v", wErr)
	}
	out := buf.String()
	want := `{"error":{"type":"profile_insufficient","message":"Tu usuario de i-DE es de perfil Consulta; para descargar datos hace falta el perfil Avanzado.","exit_code":3,"source":"ide"}}` + "\n"
	if out != want {
		t.Fatalf("error envelope mismatch:\n got: %s\nwant: %s", out, want)
	}
}

// TestExitCodesPinned pins every exit code of ARRANQUE 6.3.
func TestExitCodesPinned(t *testing.T) {
	cases := []struct {
		typ  string
		code int
	}{
		{TypeInternal, 1},
		{TypeUsage, 2},
		{TypeSourceUnsupported, 2},
		{TypeCancelled, 2},
		{TypeConfirmationRequired, 2},
		{TypeAuthRequired, 3},
		{TypeAuthFailed, 3},
		{TypeProfileInsufficient, 3},
		{TypeSecondFactorRequired, 3},
		{TypeNotFound, 4},
		{TypeDataNotAvailable, 4},
		{TypeUpstreamUnavailable, 5},
		{TypeRateLimited, 5},
		{TypeBlocked, 5},
		{TypeNetwork, 6},
		{TypeAPIChanged, 7},
	}
	for _, tc := range cases {
		if got, want := NewError(tc.typ, "msg with credentials: hunter2").ExitCode, tc.code; got != want {
			t.Errorf("%s exit code = %d, want %d", tc.typ, got, want)
		}
	}
	if got := ExitCodeFor(ErrInterrupted); got != 130 {
		t.Errorf("interrupted exit code = %d, want 130", got)
	}
	if got := ExitCodeFor(errors.New("mystery")); got != 1 {
		t.Errorf("unknown error exit code = %d, want 1", got)
	}
}

// TestUnknownTypeFallsBackToInternal pins that an error whose type is not in
// the taxonomy of 6.3 is treated as internal, never invented a code.
func TestUnknownTypeFallsBackToInternal(t *testing.T) {
	err := NewError("no_such_type", "boom")
	if err.ExitCode != 1 || err.Type != TypeInternal {
		t.Fatalf("unknown type must map to internal/1, got %+v", err)
	}
}

// TestPlainErrorBecomesInternalEnvelope pins that a bare error raised anywhere
// still leaves with the envelope of 6.3, typed internal.
func TestPlainErrorBecomesInternalEnvelope(t *testing.T) {
	var buf bytes.Buffer
	if wErr := WriteError(&buf, errors.New("unexpected nil")); wErr != nil {
		t.Fatalf("WriteError: %v", wErr)
	}
	out := buf.String()
	if !strings.Contains(out, `"type":"internal"`) || !strings.Contains(out, `"exit_code":1`) {
		t.Fatalf("plain errors must render as the internal envelope: %s", out)
	}
}

// TestWriteErrorSingleLine pins that the error envelope is exactly one JSON
// value on one line, so an agent reading stderr can parse every failure the
// same way.
func TestWriteErrorSingleLine(t *testing.T) {
	var buf bytes.Buffer
	err := NewError(TypeRateLimited, "Demasiadas peticiones; espera 60 segundos.")
	if wErr := WriteError(&buf, err); wErr != nil {
		t.Fatalf("WriteError: %v", wErr)
	}
	out := strings.TrimSuffix(buf.String(), "\n")
	if strings.Contains(out, "\n") {
		t.Fatalf("error envelope must be a single line: %q", buf.String())
	}
	var parsed map[string]map[string]any
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("error envelope is not valid JSON: %v\n%s", err, out)
	}
	if parsed["error"]["exit_code"] != float64(5) {
		t.Fatalf("exit_code = %v, want 5", parsed["error"]["exit_code"])
	}
	if _, ok := parsed["error"]["source"]; ok {
		t.Fatalf("source must be omitted when unknown: %s", out)
	}
}

// TestInterruptedSentinel pins code 130: the interrupted error carries the
// exit code of 6.3 without pretending to be one of the typed sources.
func TestInterruptedSentinel(t *testing.T) {
	if !errors.Is(ErrInterrupted, ErrInterrupted) {
		t.Fatal("ErrInterrupted must be an errors.Is sentinel")
	}
	r := WrapInterrupted(errors.New("cancelled by the terminal"))
	if !errors.Is(r, ErrInterrupted) {
		t.Fatalf("WrapInterrupted must wrap the sentinel, got %v", r)
	}
	if got := ExitCodeFor(r); got != 130 {
		t.Fatalf("exit code = %d, want 130", got)
	}
	if got := ExitCodeFor(errors.New("mystery")); got != 1 {
		t.Errorf("unknown error exit code = %d, want 1", got)
	}
}
