package model

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// figureScale is the exact scale every figure in the contract serialises
// with (P-09): three decimals for kWh, kW and the ratio.
const figureScale = 3

// parseFigure is the single reader behind the figure types: it keeps the
// source's bytes byte-exactly capturable, so it rejects anything that would
// need more than figureScale decimals (the source, not the model, rounds).
func parseFigure(text, what string) (decimal.Decimal, error) {
	d, err := decimal.NewFromString(strings.TrimSpace(text))
	if err != nil {
		return decimal.Decimal{}, fmt.Errorf("%s: %w", what, err)
	}
	if d.Exponent() < -figureScale {
		return decimal.Decimal{}, fmt.Errorf("%s %q carries more than %d decimals", what, text, figureScale)
	}
	return d, nil
}

// marshalFigure serialises a figure as a JSON string with exactly
// figureScale decimals.
func marshalFigure(d decimal.Decimal) ([]byte, error) {
	return json.Marshal(d.StringFixed(figureScale))
}

// unmarshalFigureJSON reads a JSON figure: a quoted decimal string or null
// (which leaves the zero value, matching the *pointer nil case of payload
// fields).
func unmarshalFigureJSON(b []byte, what string, into *decimal.Decimal) error {
	s := strings.TrimSpace(string(b))
	if s == "null" {
		*into = decimal.Decimal{}
		return nil
	}
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' || strings.ContainsAny(s[1:len(s)-1], "\\") {
		return fmt.Errorf("%s: expected a plain JSON string decimal, got %s", what, s)
	}
	d, err := parseFigure(s[1:len(s)-1], what)
	if err != nil {
		return err
	}
	*into = d
	return nil
}

// KWH is an exact energy quantity in kilowatt-hours. The zero value is a
// real "0.000"; a missing hour has no KWH at all (a nil *KWH field in the
// payload, P-04).
type KWH struct {
	decimal.Decimal
}

// NewKWH builds a KWH from its source text. It keeps the value byte-exactly
// restorable, so text with more than three decimals is rejected: the source,
// not the contract, rounds (P-09).
func NewKWH(text string) (KWH, error) {
	d, err := parseFigure(text, "kwh")
	if err != nil {
		return KWH{}, err
	}
	return KWH{d}, nil
}

func (k KWH) MarshalJSON() ([]byte, error) { return marshalFigure(k.Decimal) }
func (k *KWH) UnmarshalJSON(b []byte) error {
	return unmarshalFigureJSON(b, "kwh", &k.Decimal)
}

func (k KWH) MarshalText() ([]byte, error) { return []byte(k.StringFixed(figureScale)), nil }
func (k *KWH) UnmarshalText(b []byte) error {
	d, err := parseFigure(string(b), "kwh")
	if err != nil {
		return err
	}
	k.Decimal = d
	return nil
}

// PowerKW is an exact power quantity in kilowatts: measured maxima and
// contracted power use the same scale (P-09).
type PowerKW struct {
	decimal.Decimal
}

// NewPowerKW builds a PowerKW from its source text, with the same
// byte-exactness rule as NewKWH.
func NewPowerKW(text string) (PowerKW, error) {
	d, err := parseFigure(text, "kw")
	if err != nil {
		return PowerKW{}, err
	}
	return PowerKW{d}, nil
}

func (p PowerKW) MarshalJSON() ([]byte, error) { return marshalFigure(p.Decimal) }
func (p *PowerKW) UnmarshalJSON(b []byte) error {
	return unmarshalFigureJSON(b, "kw", &p.Decimal)
}

func (p PowerKW) MarshalText() ([]byte, error) { return []byte(p.StringFixed(figureScale)), nil }
func (p *PowerKW) UnmarshalText(b []byte) error {
	d, err := parseFigure(string(b), "kw")
	if err != nil {
		return err
	}
	p.Decimal = d
	return nil
}

// Ratio is the derived, dimensionless figure of a max-power comparison: a
// fact to read, never a recommendation (P-10). Deriving kw/contracted with
// its rounding choice is the calling layer's job; the contract carries the
// already-rounded figure.
type Ratio struct {
	decimal.Decimal
}

// NewRatio builds a Ratio from an already-derived and rounded figure
// string, with the same byte-exactness rule as NewKWH.
func NewRatio(text string) (Ratio, error) {
	d, err := parseFigure(text, "ratio")
	if err != nil {
		return Ratio{}, err
	}
	return Ratio{d}, nil
}

func (r Ratio) MarshalJSON() ([]byte, error) { return marshalFigure(r.Decimal) }
func (r *Ratio) UnmarshalJSON(b []byte) error {
	return unmarshalFigureJSON(b, "ratio", &r.Decimal)
}

func (r Ratio) MarshalText() ([]byte, error) { return []byte(r.StringFixed(figureScale)), nil }
func (r *Ratio) UnmarshalText(b []byte) error {
	d, err := parseFigure(string(b), "ratio")
	if err != nil {
		return err
	}
	r.Decimal = d
	return nil
}
