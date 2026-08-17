package format

import (
	"testing"

	"iso4217/internal/amount"
)

func amountFromFloat(f float64, code string) (amount.Amount, error) {
	return amount.FromFloat(f, code)
}

func TestFormat(t *testing.T) {
	if got := Format(amount.Amount{Value: 12345, Code: "USD"}); got != "123.45 USD" {
		t.Fatalf("expected \"123.45 USD\", got %q", got)
	}
	if got := Format(amount.Amount{Value: 5000, Code: "JPY"}); got != "5000 JPY" {
		t.Fatalf("expected \"5000 JPY\", got %q", got)
	}
}

func TestFormatNegative(t *testing.T) {
	if got := Format(amount.Amount{Value: -12345, Code: "USD"}); got != "-123.45 USD" {
		t.Fatalf("expected \"-123.45 USD\", got %q", got)
	}
}

func TestFormatPadding(t *testing.T) {
	if got := Format(amount.Amount{Value: 5, Code: "USD"}); got != "0.05 USD" {
		t.Fatalf("expected \"0.05 USD\", got %q", got)
	}
	if got := Format(amount.Amount{Value: 0, Code: "USD"}); got != "0.00 USD" {
		t.Fatalf("expected \"0.00 USD\", got %q", got)
	}
}

func TestFormatUnknownCode(t *testing.T) {
	// Unknown codes must not panic; they render with zero decimals.
	if got := Format(amount.Amount{Value: 100, Code: "ZZZ"}); got != "100 ZZZ" {
		t.Fatalf("expected \"100 ZZZ\", got %q", got)
	}
}

func TestFormatHalfUp(t *testing.T) {
	// End-to-end half-up: 0.125 USD -> 13 minor units -> "0.13 USD".
	a, err := amountFromFloat(0.125, "USD")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := Format(a); got != "0.13 USD" {
		t.Fatalf("expected \"0.13 USD\", got %q", got)
	}
}
