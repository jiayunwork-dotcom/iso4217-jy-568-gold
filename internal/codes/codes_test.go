package codes

import "testing"

func TestIsValid(t *testing.T) {
	if !IsValid("USD") {
		t.Fatalf("expected USD to be valid")
	}
	if !IsValid("usd") {
		t.Fatalf("expected lowercase usd to be valid after normalization")
	}
	if IsValid("ZZZ") {
		t.Fatalf("expected ZZZ to be invalid")
	}
	if IsValid("") {
		t.Fatalf("expected empty code to be invalid")
	}
}

func TestLookup(t *testing.T) {
	cur, err := Lookup("JPY")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cur.Decimals != 0 {
		t.Fatalf("JPY should have 0 decimals, got %d", cur.Decimals)
	}
	if cur.Numeric != "392" {
		t.Fatalf("JPY numeric should be 392, got %q", cur.Numeric)
	}

	eur, err := Lookup("EUR")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if eur.Decimals != 2 {
		t.Fatalf("EUR should have 2 decimals, got %d", eur.Decimals)
	}
}

func TestLookupUnknown(t *testing.T) {
	_, err := Lookup("ZZZ")
	if err == nil {
		t.Fatalf("expected error for unknown code ZZZ")
	}
}

func TestAllNonNil(t *testing.T) {
	all := All()
	if all == nil {
		t.Fatalf("All() returned nil slice")
	}
	if len(all) < 30 {
		t.Fatalf("expected at least 30 currencies, got %d", len(all))
	}
}
