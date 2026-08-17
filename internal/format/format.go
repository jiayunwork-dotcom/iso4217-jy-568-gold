// Package format renders monetary amounts according to the currency's
// minor-unit precision.
package format

import (
	"strconv"
	"strings"

	"iso4217/internal/amount"
	"iso4217/internal/codes"
)

// Format renders a as "<int>.<frac> <CODE>", placing the decimal point at
// the currency's number of minor units. When the code is unknown the value
// is printed as an integer with the code appended (no panic).
func Format(a amount.Amount) string {
	d := 0
	if cur, err := codes.Lookup(a.Code); err == nil {
		d = cur.Decimals
	}

	neg := a.Value < 0
	v := a.Value
	if neg {
		v = -v
	}
	s := strconv.FormatInt(v, 10)

	if d > 0 && len(s) <= d {
		s = strings.Repeat("0", d+1-len(s)) + s
	}

	intPart := s
	fracPart := ""
	if d > 0 {
		intPart = s[:len(s)-d]
		fracPart = s[len(s)-d:]
	}

	res := intPart
	if fracPart != "" {
		res = res + "." + fracPart
	}
	if neg {
		res = "-" + res
	}
	return res + " " + a.Code
}
