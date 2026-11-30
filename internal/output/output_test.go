package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// sampleResponse shows the composition pattern a command will use: embed the
// envelope so schema_version and meta land at top level next to the command
// payload (docs/ARRANQUE.md 6.1).
type sampleResponse struct {
	Envelope
	Total string `json:"total"`
}

// fixedMeta returns a deterministic meta block; no render code may read a
// clock (timestamps arrive as values).
func fixedMeta() Meta {
	fetched := time.Date(2026, 11, 28, 17, 40, 0, 0, madridLike())
	through := time.Date(2026, 11, 23, 23, 59, 59, 0, madridLike())
	return NewMeta("datadis", fetched, &through, false)
}

// madridLike is a +01:00 fixed zone standing in for Europe/Madrid in tests.
func madridLike() *time.Location {
	return time.FixedZone("CET", 3600)
}

// TestEnvelopeCarriesThe6.1MetaBlock pins ARRANQUE 6.1: every response
// carries schema_version and a meta block with source, fetched_at,
// data_through, stale and not_affiliated=true.
func TestEnvelopeCarriesMetaBlock(t *testing.T) {
	resp := sampleResponse{Envelope: NewEnvelope(fixedMeta()), Total: "74.180"}
	var buf bytes.Buffer
	if err := Write(&buf, resp); err != nil {
		t.Fatalf("Write: %v", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, buf.String())
	}
	if got := parsed["schema_version"]; got != float64(SchemaVersion) {
		t.Fatalf("schema_version = %v, want %v", got, SchemaVersion)
	}
	meta, ok := parsed["meta"].(map[string]any)
	if !ok {
		t.Fatalf("meta missing or not an object: %s", buf.String())
	}
	if meta["source"] != "datadis" {
		t.Errorf("source = %v", meta["source"])
	}
	if meta["fetched_at"] != "2026-11-28T17:40:00+01:00" {
		t.Errorf("fetched_at = %v (want RFC3339 with the Madrid offset)", meta["fetched_at"])
	}
	if meta["data_through"] != "2026-11-23T23:59:59+01:00" {
		t.Errorf("data_through = %v", meta["data_through"])
	}
	if stale, ok := meta["stale"].(bool); !ok || stale {
		t.Errorf("stale = %v, want false", meta["stale"])
	}
	if affiliated, ok := meta["not_affiliated"].(bool); !ok || !affiliated {
		t.Errorf("not_affiliated = %v, want true", meta["not_affiliated"])
	}
}

// TestWriteEmitsExactlyOneJSONValue pins the --json path: one compact JSON
// value on a single line, one trailing newline, and nothing else on stdout.
func TestWriteEmitsExactlyOneJSONValue(t *testing.T) {
	resp := sampleResponse{Envelope: NewEnvelope(fixedMeta()), Total: "74.180"}
	var buf bytes.Buffer
	if err := Write(&buf, resp); err != nil {
		t.Fatalf("Write: %v", err)
	}
	out := buf.String()
	if !strings.HasSuffix(out, "}\n") {
		t.Fatalf("output must end with exactly one newline, got %q", out)
	}
	body := strings.TrimSuffix(out, "\n")
	if strings.Contains(body, "\n") {
		t.Fatalf("compact output must be a single line, got %d newlines in body", strings.Count(body, "\n"))
	}
	if strings.Contains(out, "\x1b") {
		t.Fatalf("JSON output must not contain ANSI escapes: %q", out)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if _, ok := parsed["total"]; !ok {
		t.Fatalf("payload key missing at top level: %s", out)
	}
}

// TestMetaFieldOrder pins the serialisation order of the meta block.
func TestMetaFieldOrder(t *testing.T) {
	b, err := json.Marshal(fixedMeta())
	if err != nil {
		t.Fatalf("marshal meta: %v", err)
	}
	s := string(b)
	order := []string{`"source":`, `"fetched_at":`, `"data_through":`, `"stale":`, `"not_affiliated":`}
	pos := -1
	for _, key := range order {
		i := strings.Index(s, key)
		if i < 0 {
			t.Fatalf("meta is missing %s: %s", key, s)
		}
		if i < pos {
			t.Fatalf("meta field order must be %v, got %s", order, s)
		}
		pos = i
	}
}

// TestMetaDataThroughNullable pins that an unknown data_through serialises as
// explicit null in a present field (nothing invented, nothing dropped).
func TestMetaDataThroughNullable(t *testing.T) {
	meta := NewMeta("datadis", time.Date(2026, 11, 28, 17, 40, 0, 0, time.UTC), nil, true)
	b, err := json.Marshal(meta)
	if err != nil {
		t.Fatalf("marshal meta: %v", err)
	}
	if !strings.Contains(string(b), `"data_through":null`) {
		t.Fatalf("data_through must be explicit null when unknown, got %s", b)
	}
	if !strings.Contains(string(b), `"stale":true`) {
		t.Fatalf("stale must round-trip, got %s", b)
	}
}

// TestDecimalValuesSerialiseAsStrings pins P-09 in the output contract: energy
// and money travel as decimal strings, never as JSON floats.
func TestDecimalValuesSerialiseAsStrings(t *testing.T) {
	type point struct {
		Kwh    string  `json:"kwh"`
		Amount *string `json:"amount_eur"`
	}
	resp := struct {
		Envelope
		Points []point `json:"points"`
	}{
		Envelope: NewEnvelope(fixedMeta()),
		Points:   []point{{Kwh: "11.420", Amount: strp("42.30")}},
	}
	var buf bytes.Buffer
	if err := Write(&buf, resp); err != nil {
		t.Fatalf("Write: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, `"kwh":"11.420"`) || !strings.Contains(out, `"amount_eur":"42.30"`) {
		t.Fatalf("decimal values must serialise as strings: %s", out)
	}
}

func strp(s string) *string { return &s }

// TestDiagNeverTouchesTheJSON catches the 6.3 rule: diagnostics go to the
// writer the caller gives (stderr), so stdout stays a single clean value.
func TestDiagNeverTouchesTheJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := Write(&stdout, map[string]string{"ok": "yes"}); err != nil {
		t.Fatalf("Write: %v", err)
	}
	Diag(&stderr, "retrying in %d s", 30)

	if stdout.String() != "{\"ok\":\"yes\"}\n" {
		t.Fatalf("stdout must hold exactly one JSON value, got %q", stdout.String())
	}
	if stderr.String() != "retrying in 30 s\n" {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

// TestPlainWritesVerbatimText pins the plain-text path the CLI help prints
// through (usage text is not JSON).
func TestPlainWritesVerbatimText(t *testing.T) {
	var buf bytes.Buffer
	if err := Plain(&buf, "usage text\nline two\n"); err != nil {
		t.Fatalf("Plain: %v", err)
	}
	if buf.String() != "usage text\nline two\n" {
		t.Fatalf("Plain must write verbatim, got %q", buf.String())
	}
}
