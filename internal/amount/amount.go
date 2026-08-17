// Package amount models a monetary amount as an integer number of minor
// units together with its currency code, and provides scaling and
// arithmetic helpers.
package amount

import (
	"fmt"
	"math"

	"iso4217/internal/codes"
)

// Amount is a monetary value expressed in minor units (e.g. cents) for a
// specific currency code.
type Amount struct {
	Value int64
	Code  string
}

// int64pow returns b raised to the non-negative power e.
func int64pow(b int64, e int) int64 {
	r := int64(1)
	for i := 0; i < e; i++ {
		r *= b
	}
	return r
}

// FromFloat converts a floating point value to an Amount, scaling it by the
// currency's number of minor units using half-up rounding. It returns an
// error when the code is unknown or the float is not finite.
func FromFloat(f float64, code string) (Amount, error) {
	cur, err := codes.Lookup(code)
	if err != nil {
		return Amount{}, err
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return Amount{}, fmt.Errorf("invalid numeric amount: %v", f)
	}
	scale := int64pow(10, cur.Decimals)
	scaled := f * float64(scale)
	val := int64(math.Floor(scaled + 0.5))
	return Amount{Value: val, Code: cur.Code}, nil
}

// Add returns the sum of two amounts in the same currency. It returns an
// error when the currencies differ.
func Add(a, b Amount) (Amount, error) {
	if a.Code != b.Code {
		return Amount{}, fmt.Errorf("currency mismatch: %s != %s", a.Code, b.Code)
	}
	return Amount{Value: a.Value + b.Value, Code: a.Code}, nil
}

// Sub returns the difference a - b for two amounts in the same currency. It
// returns an error when the currencies differ.
func Sub(a, b Amount) (Amount, error) {
	if a.Code != b.Code {
		return Amount{}, fmt.Errorf("currency mismatch: %s != %s", a.Code, b.Code)
	}
	return Amount{Value: a.Value - b.Value, Code: a.Code}, nil
}

// CodesOf returns the currency codes of the given amounts. For an empty
// input it returns a non-nil empty slice.
func CodesOf(as []Amount) []string {
	var out []string
	for _, a := range as {
		out = append(out, a.Code)
	}
	return out
}
