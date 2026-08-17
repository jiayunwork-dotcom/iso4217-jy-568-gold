// Package codes provides an in-memory table of common ISO 4217 currencies
// and helpers to validate and look them up.
package codes

import (
	"fmt"
	"strings"
)

// Currency describes a single ISO 4217 entry.
type Currency struct {
	Code     string
	Numeric  string
	Name     string
	Decimals int
}

// byCode maps the upper-case alphabetic code to its Currency.
var byCode = map[string]Currency{
	"USD": {"USD", "840", "US Dollar", 2},
	"EUR": {"EUR", "978", "Euro", 2},
	"GBP": {"GBP", "826", "Pound Sterling", 2},
	"JPY": {"JPY", "392", "Yen", 0},
	"CNY": {"CNY", "156", "Yuan Renminbi", 2},
	"CHF": {"CHF", "756", "Swiss Franc", 2},
	"CAD": {"CAD", "124", "Canadian Dollar", 2},
	"AUD": {"AUD", "036", "Australian Dollar", 2},
	"NZD": {"NZD", "554", "New Zealand Dollar", 2},
	"HKD": {"HKD", "344", "Hong Kong Dollar", 2},
	"SGD": {"SGD", "702", "Singapore Dollar", 2},
	"INR": {"INR", "356", "Indian Rupee", 2},
	"KRW": {"KRW", "410", "Won", 0},
	"RUB": {"RUB", "643", "Russian Ruble", 2},
	"BRL": {"BRL", "986", "Brazilian Real", 2},
	"MXN": {"MXN", "484", "Mexican Peso", 2},
	"ZAR": {"ZAR", "710", "Rand", 2},
	"SEK": {"SEK", "752", "Swedish Krona", 2},
	"NOK": {"NOK", "578", "Norwegian Krone", 2},
	"DKK": {"DKK", "208", "Danish Krone", 2},
	"PLN": {"PLN", "985", "Zloty", 2},
	"TRY": {"TRY", "949", "Turkish Lira", 2},
	"THB": {"THB", "764", "Baht", 2},
	"MYR": {"MYR", "458", "Malaysian Ringgit", 2},
	"PHP": {"PHP", "608", "Philippine Peso", 2},
	"AED": {"AED", "784", "UAE Dirham", 2},
	"SAR": {"SAR", "682", "Saudi Riyal", 2},
	"TWD": {"TWD", "901", "New Taiwan Dollar", 2},
	"ILS": {"ILS", "376", "New Israeli Sheqel", 2},
	"CZK": {"CZK", "203", "Czech Koruna", 2},
	"HUF": {"HUF", "348", "Forint", 2},
	"ISK": {"ISK", "352", "Iceland Krona", 0},
	"BHD": {"BHD", "048", "Bahraini Dinar", 3},
	"KWD": {"KWD", "414", "Kuwaiti Dinar", 3},
	"OMR": {"OMR", "512", "Rial Omani", 3},
}

// normalize upper-cases and trims the input code.
func normalize(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// IsValid reports whether code is a known ISO 4217 currency code.
func IsValid(code string) bool {
	_, ok := byCode[normalize(code)]
	return ok
}

// Lookup returns the Currency for code. It returns an error when the code
// is unknown.
func Lookup(code string) (Currency, error) {
	c, ok := byCode[normalize(code)]
	if !ok {
		return Currency{}, fmt.Errorf("unknown currency code: %q", code)
	}
	return c, nil
}

// All returns every known currency. The returned slice is never nil.
func All() []Currency {
	out := make([]Currency, 0, len(byCode))
	for _, c := range byCode {
		out = append(out, c)
	}
	return out
}
