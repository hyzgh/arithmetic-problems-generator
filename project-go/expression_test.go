package main

import (
	"reflect"
	"testing"
)

func TestInfixToPostfix(t *testing.T) {
	tests := []struct {
		expr string
		want []string
	}{
		{"3 + 4", []string{"3", "4", "+"}},
		{"3 + 4 x 5", []string{"3", "4", "5", "x", "+"}},
		{"(3 + 4) x 5", []string{"3", "4", "+", "5", "x"}},
		{"3 x 4 + 5", []string{"3", "4", "x", "5", "+"}},
		{"1'1/2 + 2'3/4", []string{"1'1/2", "2'3/4", "+"}},
	}
	for _, tt := range tests {
		got := infixToPostfix(tt.expr)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("infixToPostfix(%q) = %v, want %v", tt.expr, got, tt.want)
		}
	}
}

func TestEvaluateInfix(t *testing.T) {
	tests := []struct {
		expr string
		want Fraction
	}{
		{"3 + 4", NewFraction(7, 1, 0)},
		{"10 - 3", NewFraction(7, 1, 0)},
		{"3 x 4", NewFraction(12, 1, 0)},
		{"12 ÷ 4", NewFraction(3, 1, 0)},
		{"(3 + 4) x 5", NewFraction(35, 1, 0)},
		{"3 + 4 x 5", NewFraction(23, 1, 0)},
		{"1/2 + 1/3", NewFraction(5, 6, 0)},
		{"1'1/2 + 2'1/4", NewFraction(15, 4, 0)},
		{"(10 + 5) ÷ 3", NewFraction(5, 1, 0)},
		{"2 x 3 + 4", NewFraction(10, 1, 0)},
	}
	for _, tt := range tests {
		got := evaluateInfix(tt.expr)
		if !got.Equal(tt.want) {
			t.Errorf("evaluateInfix(%q) = %s, want %s", tt.expr, got, tt.want)
		}
	}
}

func TestAddBrackets(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"3 + 4 * 5", "(3 + 4) * 5"},
		{"3 * 4 + 5", "3 * 4 + 5"},
		{"3 + 4 + 5", "3 + 4 + 5"},
		{"3 * 4 * 5", "3 * 4 * 5"},
		{"3 + 4 + 5 * 6", "(3 + 4 + 5) * 6"},
	}
	for _, tt := range tests {
		got := addBrackets(tt.input)
		if got != tt.want {
			t.Errorf("addBrackets(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestToDisplayFormat(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"3 + 4 * 5", "3 + 4 x 5"},
		{"3 + 4 / 5", "3 + 4 ÷ 5"},
		{"1/2 + 3/4", "1/2 + 3/4"},
		{"(3 + 4) * 5 / 2", "(3 + 4) x 5 ÷ 2"},
	}
	for _, tt := range tests {
		got := toDisplayFormat(tt.input)
		if got != tt.want {
			t.Errorf("toDisplayFormat(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
