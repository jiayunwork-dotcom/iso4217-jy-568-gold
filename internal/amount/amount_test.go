package amount

import (
	"math"
	"testing"
)

func TestFromFloat(t *testing.T) {
	a, err := FromFloat(123.45, "USD")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.Value != 12345 {
		t.Fatalf("expected 12345 minor units, got %d", a.Value)
	}
	if a.Code != "USD" {
		t.Fatalf("expected code USD, got %q", a.Code)
	}

	b, err := FromFloat(100, "JPY")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if b.Value != 100 {
		t.Fatalf("expected 100 minor units for JPY, got %d", b.Value)
	}
}

func TestFromFloatRounding(t *testing.T) {
	// 0.125 USD -> 12.5 cents -> half-up -> 13.
	a, err := FromFloat(0.125, "USD")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.Value != 13 {
		t.Fatalf("expected half-up rounding to 13, got %d", a.Value)
	}

	// 2.5 JPY -> 2.5 -> half-up -> 3 (JPY has 0 decimals so scale is 1).
	b, err := FromFloat(2.5, "JPY")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if b.Value != 3 {
		t.Fatalf("expected 3, got %d", b.Value)
	}
}

func TestFromFloatUnknown(t *testing.T) {
	_, err := FromFloat(1.0, "ZZZ")
	if err == nil {
		t.Fatalf("expected error for unknown currency")
	}
}

func TestFromFloatNonFinite(t *testing.T) {
	if _, err := FromFloat(math.Inf(1), "USD"); err == nil {
		t.Fatalf("expected error for non-finite float")
	}
}

func TestAdd(t *testing.T) {
	a := Amount{Value: 100, Code: "USD"}
	b := Amount{Value: 250, Code: "USD"}
	r, err := Add(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Value != 350 {
		t.Fatalf("expected 350, got %d", r.Value)
	}
}

func TestAddMismatch(t *testing.T) {
	a := Amount{Value: 100, Code: "USD"}
	b := Amount{Value: 250, Code: "EUR"}
	if _, err := Add(a, b); err == nil {
		t.Fatalf("expected currency mismatch error")
	}
}

func TestSub(t *testing.T) {
	a := Amount{Value: 500, Code: "USD"}
	b := Amount{Value: 200, Code: "USD"}
	r, err := Sub(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Value != 300 {
		t.Fatalf("expected 300, got %d", r.Value)
	}

	if _, err := Sub(a, Amount{Value: 1, Code: "EUR"}); err == nil {
		t.Fatalf("expected currency mismatch error")
	}
}

func TestCodesOfEmpty(t *testing.T) {
	out := CodesOf(nil)
	if out == nil {
		t.Fatalf("expected non-nil slice for nil input")
	}
	if len(out) != 0 {
		t.Fatalf("expected empty slice, got len %d", len(out))
	}

	out2 := CodesOf([]Amount{{Value: 1, Code: "USD"}, {Value: 2, Code: "EUR"}})
	if len(out2) != 2 || out2[0] != "USD" || out2[1] != "EUR" {
		t.Fatalf("unexpected CodesOf result: %v", out2)
	}
}
