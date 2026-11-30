package model

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aam9063/iberdrola-cli/internal/output"
)

// The golden payloads are the three full command responses of the model
// contract (docs/ARRANQUE.md 4.1-4.3): the output envelope (schema_version,
// meta) next to the model payload. The envelope type lives in internal/output;
// the tests compose them the way the binary will, while the package itself
// must not depend on it at build time.
//
// Golden files: testdata/model/<payload>.golden.json. They are compared
// byte-for-byte against what the types emit, and the round trip (unmarshal
// the golden, re-marshal) must produce the same bytes.

const goldenDir = "../../testdata/model"

type supplyView struct {
	output.Envelope
	Warnings []string `json:"warnings"`
	Supply   Supply   `json:"supply"`
}

type consumptionView struct {
	output.Envelope
	Warnings []string `json:"warnings"`
	Consumption
}

type maxPowerView struct {
	output.Envelope
	Warnings []string `json:"warnings"`
	MaxPower
}

func goldenBytes(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(goldenDir, name))
	if err != nil {
		t.Fatalf("read golden %s: %v", name, err)
	}
	return b
}

func madrid(year int, month time.Month, day, hour, minute int, zone *time.Location) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, zone)
}

func timeParse(s string) (time.Time, error) {
	return time.Parse(time.RFC3339, s)
}

func zeroDecimal() KWH {
	var k KWH
	return k
}

func marshalView(t *testing.T, v any) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(v); err != nil {
		t.Fatalf("marshal view: %v", err)
	}
	return buf.Bytes()
}

func unmarshalView(t *testing.T, golden []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(golden, v); err != nil {
		t.Fatalf("unmarshal golden: %v", err)
	}
}

func testEnvelope(t *testing.T, fetchedAt, dataThrough string) output.Envelope {
	t.Helper()
	fetched, err := timeParse(fetchedAt)
	if err != nil {
		t.Fatalf("parse fetched_at %q: %v", fetchedAt, err)
	}
	var through *time.Time
	if dataThrough != "" {
		dt, err := timeParse(dataThrough)
		if err != nil {
			t.Fatalf("parse data_through %q: %v", dataThrough, err)
		}
		through = &dt
	}
	return output.NewEnvelope(output.NewMeta("datadis", fetched, through, false))
}

// assertGoldenPayload runs the two golden invariants of one payload: the
// emitted bytes equal the committed golden, and (unmarshal, re-marshal) of
// the committed golden produces the same bytes again.
//
// The three test bodies below build only their own payload; a shared
// factory would hide which payload a failure belongs to.
func assertGoldenPayload(t *testing.T, goldenName string, want, parsed any) []byte {
	t.Helper()
	golden := goldenBytes(t, goldenName)
	emitted := marshalView(t, want)
	if !bytes.Equal(emitted, golden) {
		t.Fatalf("%s mismatch:\n  emitted: %s\n   golden: %s", goldenName, emitted, golden)
	}
	unmarshalView(t, golden, parsed)
	round := marshalView(t, parsed)
	if !bytes.Equal(round, golden) {
		t.Fatalf("%s round trip changed the bytes:\n  round: %s\n golden: %s", goldenName, round, golden)
	}
	return golden
}

func TestGoldenSupplyByteForByte(t *testing.T) {
	p1, err := NewPowerKW("4.600")
	if err != nil {
		t.Fatalf("NewPowerKW: %v", err)
	}
	p2, err := NewPowerKW("4.600")
	if err != nil {
		t.Fatalf("NewPowerKW: %v", err)
	}
	tariff := "2.0TD"
	want := supplyView{
		Envelope: testEnvelope(t, "2025-11-28T17:40:00+01:00", "2025-11-23T23:59:59+01:00"),
		Warnings: []string{},
		Supply: Supply{
			Alias:             "casa",
			CUPSMasked:        "ES0021…AB1F",
			Distributor:       "i-DE",
			Tariff:            &tariff,
			ContractedPowerKW: []PeriodPower{{Period: "P1", KW: p1}, {Period: "P2", KW: p2}},
			Sources:           []string{"datadis"},
			Territory:         TerritoryPeninsula,
		},
	}
	assertGoldenPayload(t, "supply.golden.json", want, new(supplyView))
}

func TestGoldenConsumptionByteForByte(t *testing.T) {
	real1, err := NewKWH("0.480")
	if err != nil {
		t.Fatalf("NewKWH: %v", err)
	}
	repeatedFirst, err := NewKWH("0.310")
	if err != nil {
		t.Fatalf("NewKWH: %v", err)
	}
	repeatedSecond, err := NewKWH("0.280")
	if err != nil {
		t.Fatalf("NewKWH: %v", err)
	}
	realZero, err := NewKWH("0.000")
	if err != nil {
		t.Fatalf("NewKWH: %v", err)
	}
	exported, err := NewKWH("0.015")
	if err != nil {
		t.Fatalf("NewKWH: %v", err)
	}
	exportTotal, err := NewKWH("0.015")
	if err != nil {
		t.Fatalf("NewKWH: %v", err)
	}
	total, err := NewKWH("1.070")
	if err != nil {
		t.Fatalf("NewKWH: %v", err)
	}
	want := consumptionView{
		Envelope: testEnvelope(t, "2025-10-27T08:15:00+01:00", "2025-10-26T23:59:59+01:00"),
		Warnings: []string{},
		Consumption: Consumption{
			Supply: SupplyRef{Alias: "casa", CUPSMasked: "ES0021…AB1F"},
			By:     ByHour,
			Points: []Point{
				{
					Start:       madrid(2025, time.October, 25, 21, 0, madridSummer),
					End:         madrid(2025, time.October, 25, 22, 0, madridSummer),
					KWH:         &real1,
					Status:      StatusReal,
					ExportedKWH: &exported,
				},
				{
					// The repeated hour of the 25-hour DST day, and the
					// estimated value the source provides for it.
					Start:  madrid(2025, time.October, 26, 2, 0, madridSummer),
					End:    madrid(2025, time.October, 26, 3, 0, madridSummer),
					KWH:    &repeatedFirst,
					Status: StatusReal,
				},
				{
					// Second pass of the repeated hour: same wall clock,
					// different instant (+01:00).
					Start:  madrid(2025, time.October, 26, 2, 0, madridWinter),
					End:    madrid(2025, time.October, 26, 3, 0, madridWinter),
					KWH:    &repeatedSecond,
					Status: StatusEstimated,
				},
				{
					// A measured zero is a real value of exactly 0.000.
					Start:  madrid(2025, time.October, 26, 17, 0, madridWinter),
					End:    madrid(2025, time.October, 26, 18, 0, madridWinter),
					KWH:    &realZero,
					Status: StatusReal,
				},
				{
					// A missing hour carries no value at all (P-04).
					Start:  madrid(2025, time.October, 26, 23, 0, madridWinter),
					End:    madrid(2025, time.October, 27, 0, 0, madridWinter),
					KWH:    nil,
					Status: StatusMissing,
				},
			},
			Totals: Totals{KWH: total, ExportedKWH: &exportTotal},
		},
	}
	assertGoldenPayload(t, "consumption.golden.json", want, new(consumptionView))
}

func TestGoldenMaxPowerByteForByte(t *testing.T) {
	kwP1, err := NewPowerKW("4.630")
	if err != nil {
		t.Fatalf("NewPowerKW: %v", err)
	}
	contracted, err := NewPowerKW("4.600")
	if err != nil {
		t.Fatalf("NewPowerKW: %v", err)
	}
	ratioP1, err := NewRatio("1.007")
	if err != nil {
		t.Fatalf("NewRatio: %v", err)
	}
	kwP2, err := NewPowerKW("3.780")
	if err != nil {
		t.Fatalf("NewPowerKW: %v", err)
	}
	ratioP2, err := NewRatio("0.822")
	if err != nil {
		t.Fatalf("NewRatio: %v", err)
	}
	kwDecember, err := NewPowerKW("2.150")
	if err != nil {
		t.Fatalf("NewPowerKW: %v", err)
	}
	want := maxPowerView{
		Envelope: testEnvelope(t, "2025-11-28T17:40:00+01:00", "2025-11-23T23:59:59+01:00"),
		Warnings: []string{},
		MaxPower: MaxPower{
			Supply: SupplyRef{Alias: "casa", CUPSMasked: "ES0021…AB1F"},
			Year:   2025,
			Maxima: []MaxPowerPoint{
				{
					Period:       "P1",
					Timestamp:    madrid(2025, time.March, 17, 14, 21, madridWinter),
					KW:           kwP1,
					ContractedKW: &contracted,
					Ratio:        &ratioP1,
				},
				{
					Period:       "P2",
					Timestamp:    madrid(2025, time.February, 16, 3, 7, madridWinter),
					KW:           kwP2,
					ContractedKW: &contracted,
					Ratio:        &ratioP2,
				},
				{
					// The source did not say the contracted power for this
					// period: null, never invented, and the ratio stays null
					// with it (P-10). The timestamp must precede data_through:
					// a maximum dated after the run that reported it would be
					// an impossible fixture, and this is the one every producer
					// will copy.
					Period:       "P1",
					Timestamp:    madrid(2025, time.November, 9, 20, 4, madridWinter),
					KW:           kwDecember,
					ContractedKW: nil,
					Ratio:        nil,
				},
			},
		},
	}
	assertGoldenPayload(t, "max-power.golden.json", want, new(maxPowerView))
}

func TestRealZeroIsNotConfusableWithMissing(t *testing.T) {
	view := new(consumptionView)
	unmarshalView(t, goldenBytes(t, "consumption.golden.json"), view)
	var zeroPoint, missingPoint *Point
	for i := range view.Consumption.Points {
		p := &view.Consumption.Points[i]
		switch {
		case p.Status == StatusReal && p.KWH != nil && p.KWH.Equal(zeroDecimal().Decimal):
			zeroPoint = p
		case p.Status == StatusMissing && p.KWH == nil:
			missingPoint = p
		}
	}
	if zeroPoint == nil || missingPoint == nil {
		t.Fatalf("golden must contain a real zero and a missing hour; got %v", view.Consumption.Points)
	}
	zeroBytes := marshalView(t, zeroPoint)
	missingBytes := marshalView(t, missingPoint)
	if bytes.Equal(zeroBytes, missingBytes) {
		t.Fatal("a measured zero and a missing hour serialised identically")
	}
	if !bytes.Contains(zeroBytes, []byte(`"kwh":"0.000"`)) {
		t.Fatalf("real zero must carry the exact %q string; got %s", "0.000", zeroBytes)
	}
	if !bytes.Contains(missingBytes, []byte(`"kwh":null`)) {
		t.Fatalf("missing hour must carry null, got %s", missingBytes)
	}
}

func TestUnavailableContractedPowerIsNotConfusableWithZero(t *testing.T) {
	view := new(maxPowerView)
	unmarshalView(t, goldenBytes(t, "max-power.golden.json"), view)
	var nullEntry, valuedEntry *MaxPowerPoint
	for i := range view.MaxPower.Maxima {
		p := &view.MaxPower.Maxima[i]
		switch {
		case p.ContractedKW == nil && p.Ratio == nil:
			nullEntry = p
		case p.ContractedKW != nil && p.Ratio != nil:
			valuedEntry = p
		}
	}
	if nullEntry == nil || valuedEntry == nil {
		t.Fatalf("golden must contrast null contracted power with a valued one; got %v", view.MaxPower.Maxima)
	}
	nullBytes := marshalView(t, nullEntry)
	valuedBytes := marshalView(t, valuedEntry)
	if bytes.Equal(nullBytes, valuedBytes) {
		t.Fatal("null contracted power and a valued one serialised identically")
	}
	if !bytes.Contains(nullBytes, []byte(`"contracted_kw":null`)) {
		t.Fatalf("unknown contracted power must be null, got %s", nullBytes)
	}
	if !bytes.Contains(valuedBytes, []byte(`"contracted_kw":"4.600"`)) {
		t.Fatalf("contracted power must carry the exact string, got %s", valuedBytes)
	}
}

func TestFullCUPSIsAbsentUnlessAsked(t *testing.T) {
	// The full CUPS is a separate field that stays untouched unless the
	// caller fills it (--show-cups): with the field empty it must not even
	// be serialised as an empty string.
	s := Supply{
		Alias:             "casa",
		CUPSMasked:        "ES0021…AB1F",
		Distributor:       "i-DE",
		ContractedPowerKW: []PeriodPower{},
		Sources:           []string{"datadis"},
	}
	got := marshalView(t, s)
	if bytes.Contains(got, []byte(`"cups"`)) {
		t.Fatalf("empty CUPS field must be omitted entirely; got %s", got)
	}
	full := "ES00210000000000000001AB1F"
	s.CUPS = full
	got = marshalView(t, s)
	if !bytes.Contains(got, []byte(`"cups":"`+full+`"`)) {
		t.Fatalf("the full CUPS must serialise when explicitly set; got %s", got)
	}
}

func TestUnknownTariffIsNullNotAbsent(t *testing.T) {
	s := Supply{
		Alias:             "casa",
		CUPSMasked:        "ES0021…AB1F",
		Distributor:       "i-DE",
		ContractedPowerKW: []PeriodPower{},
		Sources:           []string{"datadis"},
	}
	got := marshalView(t, s)
	if !bytes.Contains(got, []byte(`"tariff":null`)) {
		t.Fatalf("an unknown tariff must serialise as null (never invented); got %s", got)
	}
}
