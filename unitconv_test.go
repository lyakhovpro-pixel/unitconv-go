package unitconv

import (
	"errors"
	"math"
	"testing"
)

func closeEnough(a, b, tolerance float64) bool {
	scale := math.Max(math.Abs(b), 1)
	return math.Abs(a-b)/scale <= tolerance
}

func TestReferenceConversions(t *testing.T) {
	tests := []struct {
		value    float64
		from, to string
		want     float64
	}{
		{1, "km", "m", 1000},
		{1, "m", "cm", 100},
		{1, "in", "mm", 25.4},
		{1, "ft", "in", 12},
		{1, "yd", "ft", 3},
		{1, "mi", "ft", 5280},
		{1, "kg", "g", 1000},
		{1, "lb", "oz", 16},
		{1, "bar", "kPa", 100},
		{1, "atm", "Pa", 101325},
		{1, "psi", "Pa", 6894.757293168},
		{0, "C", "F", 32},
		{100, "C", "F", 212},
		{32, "F", "C", 0},
		{273.15, "K", "C", 0},
		{491.67, "R", "F", 32},
	}
	for _, test := range tests {
		got, err := Convert(test.value, test.from, test.to)
		if err != nil {
			t.Fatalf("Convert(%g, %q, %q): %v", test.value, test.from, test.to, err)
		}
		if !closeEnough(got, test.want, 1e-12) {
			t.Errorf("Convert(%g, %q, %q) = %.15g, want %.15g", test.value, test.from, test.to, got, test.want)
		}
	}
}

func TestRoundTrips(t *testing.T) {
	pairs := [][2]string{{"km", "mi"}, {"cm", "in"}, {"kg", "lb"}, {"Pa", "psi"}, {"C", "F"}, {"K", "R"}}
	for _, pair := range pairs {
		forward, err := Convert(7.25, pair[0], pair[1])
		if err != nil {
			t.Fatal(err)
		}
		back, err := Convert(forward, pair[1], pair[0])
		if err != nil {
			t.Fatal(err)
		}
		if !closeEnough(back, 7.25, 1e-12) {
			t.Errorf("round trip %s/%s = %.15g", pair[0], pair[1], back)
		}
	}
}

func TestErrorsAndRegistry(t *testing.T) {
	if _, err := Convert(1, "m", "kg"); !errors.Is(err, ErrIncompatible) {
		t.Fatalf("expected ErrIncompatible, got %v", err)
	}
	if _, err := Convert(1, "missing", "m"); !errors.Is(err, ErrUnknownUnit) {
		t.Fatalf("expected ErrUnknownUnit, got %v", err)
	}
	units := Units()
	if len(units) != 22 {
		t.Fatalf("Units() returned %d entries, want 22", len(units))
	}
	units[0].Name = "changed"
	again := Units()
	if again[0].Name == "changed" {
		t.Fatal("Units returned shared mutable state")
	}
}
