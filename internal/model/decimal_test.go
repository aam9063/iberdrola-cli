package model

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"
)

// Madrid offsets for invented test data (docs/ARRANQUE.md 4.2: timestamps
// carry the Europe/Madrid offset; docs/tarifas.md 3: DST-day instants are the
// model layer's responsibility). Values are assigned by the caller: the
// package itself never reads the wall clock.
var (
	madridWinter = time.FixedZone("CET", 3600)
	madridSummer = time.FixedZone("CEST", 7200)
)

func TestKWHSerialisesWithThreeDecimals(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"normalises the scale", "1.2", "1.200"},
		{"keeps an exact value", "0.480", "0.480"},
		{"integer value", "74", "74.000"},
		{"negative value", "-0.015", "-0.015"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kwh, err := NewKWH(tt.in)
			if err != nil {
				t.Fatalf("NewKWH(%q): %v", tt.in, err)
			}
			got, err := json.Marshal(kwh)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(got) != `"`+tt.want+`"` {
				t.Fatalf("NewKWH(%q) serialised as %s, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestKWHRejectsMoreThanThreeDecimals(t *testing.T) {
	const in = "1.2345"
	if _, err := NewKWH(in); err == nil {
		t.Fatalf("NewKWH(%q) accepted a value the contract cannot represent byte-exactly", in)
	}
	var kwh KWH
	if err := json.Unmarshal([]byte(`"1.2345"`), &kwh); err == nil {
		t.Fatalf("unmarshal %q accepted: more than three decimals is a contract violation (P-09)", in)
	}
}

func TestKWHUnmarshalMarshalRoundTrip(t *testing.T) {
	var kwh KWH
	if err := json.Unmarshal([]byte(`"0.480"`), &kwh); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	got, err := json.Marshal(kwh)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(got) != `"0.480"` {
		t.Fatalf("round trip changed the bytes: %s", got)
	}
}

func TestKWRejectsQuantityWithoutScale(t *testing.T) {
	// A kW figure must come with the source's decimal text: "4.6" has scale
	// 1, accepted; "4.6367" would round on marshal and lose the source's
	// bytes, rejected.
	if _, err := NewPowerKW("4.6"); err != nil {
		t.Fatalf("NewPowerKW(4.6): %v", err)
	}
	if _, err := NewPowerKW("4.6367"); err == nil {
		t.Fatal("NewPowerKW(4.6367) accepted a value that cannot be marshalled byte-exactly")
	}
}

func TestRatioSerialisesWithThreeDecimals(t *testing.T) {
	ratio, err := NewRatio("1.2")
	if err != nil {
		t.Fatalf("NewRatio: %v", err)
	}
	got, err := json.Marshal(ratio)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(got) != `"1.200"` {
		t.Fatalf("ratio serialised as %s, want \"1.200\"", got)
	}
}

func TestFiguresRejectNonNumberText(t *testing.T) {
	const in = "not-a-number"
	if _, err := NewKWH(in); err == nil {
		t.Fatal("NewKWH accepted non-numeric text")
	}
	if _, err := NewPowerKW(in); err == nil {
		t.Fatal("NewPowerKW accepted non-numeric text")
	}
	if _, err := NewRatio(in); err == nil {
		t.Fatal("NewRatio accepted non-numeric text")
	}
}

func TestNullDecodesToZeroValue(t *testing.T) {
	var kwh KWH
	if err := json.Unmarshal([]byte(`null`), &kwh); err != nil {
		t.Fatalf("unmarshal null: %v", err)
	}
	got, err := json.Marshal(kwh)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(got) != `"0.000"` {
		t.Fatalf("zero value serialised as %s", got)
	}
}

func TestRepeatedHourOffsetsAreDistinctBytes(t *testing.T) {
	// The repeated hour of a 25-hour DST day appears twice: once at +02:00,
	// once at +01:00. Same wall clock, different instants, different bytes —
	// this is what makes the two hours distinguishable (docs/tarifas.md 3).
	first := time.Date(2025, time.October, 26, 2, 0, 0, 0, madridSummer)
	second := time.Date(2025, time.October, 26, 2, 0, 0, 0, madridWinter)
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(first); err != nil {
		t.Fatalf("encode first: %v", err)
	}
	firstBytes := append([]byte(nil), buf.Bytes()...) // buf.Bytes aliases the buffer
	buf.Reset()
	if err := json.NewEncoder(&buf).Encode(second); err != nil {
		t.Fatalf("encode second: %v", err)
	}
	if bytes.Equal(firstBytes, buf.Bytes()) {
		t.Fatalf("the two passes of the repeated hour serialised identically: %s", firstBytes)
	}
	if !bytes.Contains(firstBytes, []byte("+02:00")) || !bytes.Contains(buf.Bytes(), []byte("+01:00")) {
		t.Fatalf("offsets lost: %s / %s", firstBytes, buf.Bytes())
	}
}
