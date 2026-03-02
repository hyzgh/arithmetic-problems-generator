package main

import "testing"

func TestGCD(t *testing.T) {
	tests := []struct{ a, b, want int }{
		{6, 4, 2},
		{12, 8, 4},
		{7, 3, 1},
		{0, 5, 5},
		{5, 0, 5},
		{0, 0, 1},
		{-6, 4, 2},
		{6, -4, 2},
	}
	for _, tt := range tests {
		if got := gcd(tt.a, tt.b); got != tt.want {
			t.Errorf("gcd(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestNewFraction(t *testing.T) {
	tests := []struct {
		mole, deno, coef int
		wantMole, wantDeno int
	}{
		{3, 5, 0, 3, 5},
		{2, 4, 0, 1, 2},
		{3, 5, 2, 13, 5},
		{0, 5, 3, 3, 1},
		{0, 1, 0, 0, 1},
	}
	for _, tt := range tests {
		f := NewFraction(tt.mole, tt.deno, tt.coef)
		if f.mole != tt.wantMole || f.deno != tt.wantDeno {
			t.Errorf("NewFraction(%d, %d, %d) = {%d, %d}, want {%d, %d}",
				tt.mole, tt.deno, tt.coef, f.mole, f.deno, tt.wantMole, tt.wantDeno)
		}
	}
}

func TestFractionArithmetic(t *testing.T) {
	a := NewFraction(1, 2, 0)
	b := NewFraction(1, 3, 0)

	sum := a.Add(b)
	if !sum.Equal(NewFraction(5, 6, 0)) {
		t.Errorf("1/2 + 1/3 = %s, want 5/6", sum)
	}

	diff := a.Sub(b)
	if !diff.Equal(NewFraction(1, 6, 0)) {
		t.Errorf("1/2 - 1/3 = %s, want 1/6", diff)
	}

	prod := a.Mul(b)
	if !prod.Equal(NewFraction(1, 6, 0)) {
		t.Errorf("1/2 * 1/3 = %s, want 1/6", prod)
	}

	quot := a.Div(b)
	if !quot.Equal(NewFraction(3, 2, 0)) {
		t.Errorf("1/2 / 1/3 = %s, want 3/2", quot)
	}

	// Test with mixed numbers
	c := NewFraction(1, 4, 2) // 2'1/4 = 9/4
	d := NewFraction(3, 4, 1) // 1'3/4 = 7/4
	sum2 := c.Add(d)
	if !sum2.Equal(NewFraction(4, 1, 0)) {
		t.Errorf("2'1/4 + 1'3/4 = %s, want 4", sum2)
	}
}

func TestFractionString(t *testing.T) {
	tests := []struct {
		f    Fraction
		want string
	}{
		{NewFraction(0, 1, 0), "0"},
		{NewFraction(5, 1, 0), "5"},
		{NewFraction(3, 7, 0), "3/7"},
		{NewFraction(3, 5, 2), "2'3/5"},
		{NewFraction(0, 5, 3), "3"},
		{NewFraction(1, 2, 0), "1/2"},
		{NewFraction(7, 2, 0), "3'1/2"},
	}
	for _, tt := range tests {
		if got := tt.f.String(); got != tt.want {
			t.Errorf("Fraction{%d,%d}.String() = %q, want %q", tt.f.mole, tt.f.deno, got, tt.want)
		}
	}
}

func TestParseFraction(t *testing.T) {
	tests := []struct {
		s    string
		want Fraction
	}{
		{"0", NewFraction(0, 1, 0)},
		{"42", NewFraction(42, 1, 0)},
		{"3/7", NewFraction(3, 7, 0)},
		{"2'3/5", NewFraction(3, 5, 2)},
		{"1/2", NewFraction(1, 2, 0)},
	}
	for _, tt := range tests {
		got := ParseFraction(tt.s)
		if !got.Equal(tt.want) {
			t.Errorf("ParseFraction(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestFractionRoundTrip(t *testing.T) {
	fractions := []Fraction{
		NewFraction(0, 1, 0),
		NewFraction(5, 1, 0),
		NewFraction(3, 7, 0),
		NewFraction(3, 5, 2),
		NewFraction(1, 2, 0),
		NewFraction(7, 2, 0),
	}
	for _, f := range fractions {
		s := f.String()
		parsed := ParseFraction(s)
		if !parsed.Equal(f) {
			t.Errorf("Round trip failed: %v -> %q -> %v", f, s, parsed)
		}
	}
}

func TestFractionComparisons(t *testing.T) {
	a := NewFraction(1, 2, 0)
	b := NewFraction(1, 3, 0)
	c := NewFraction(1, 2, 0)

	if !a.Equal(c) {
		t.Error("1/2 should equal 1/2")
	}
	if a.Equal(b) {
		t.Error("1/2 should not equal 1/3")
	}
	if a.Less(b) {
		t.Error("1/2 should not be less than 1/3")
	}
	if !b.Less(a) {
		t.Error("1/3 should be less than 1/2")
	}
}
