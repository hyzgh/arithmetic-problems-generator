package main

import (
	"fmt"
	"strconv"
)

type Fraction struct {
	mole int // numerator of the improper fraction
	deno int // denominator
}

func gcd(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	if a == 0 {
		return 1
	}
	return a
}

func NewFraction(mole, deno, coef int) Fraction {
	g := gcd(mole, deno)
	if g < 1 {
		g = 1
	}
	return Fraction{
		mole: (mole + coef*deno) / g,
		deno: deno / g,
	}
}

func (f Fraction) Add(o Fraction) Fraction {
	return NewFraction(f.mole*o.deno+o.mole*f.deno, f.deno*o.deno, 0)
}

func (f Fraction) Sub(o Fraction) Fraction {
	return NewFraction(f.mole*o.deno-o.mole*f.deno, f.deno*o.deno, 0)
}

func (f Fraction) Mul(o Fraction) Fraction {
	return NewFraction(f.mole*o.mole, f.deno*o.deno, 0)
}

func (f Fraction) Div(o Fraction) Fraction {
	return NewFraction(f.mole*o.deno, f.deno*o.mole, 0)
}

func (f Fraction) Equal(o Fraction) bool {
	return f.mole*o.deno == o.mole*f.deno
}

func (f Fraction) Less(o Fraction) bool {
	return f.mole*o.deno < o.mole*f.deno
}

func (f Fraction) IsNegative() bool {
	return f.mole < 0 || f.deno < 0
}

func (f Fraction) IsZero() bool {
	return f.mole == 0
}

func (f Fraction) String() string {
	coef := f.mole / f.deno
	rem := f.mole % f.deno
	if coef != 0 {
		if rem != 0 {
			return fmt.Sprintf("%d'%d/%d", coef, rem, f.deno)
		}
		return strconv.Itoa(coef)
	}
	if rem != 0 {
		return fmt.Sprintf("%d/%d", rem, f.deno)
	}
	return "0"
}

func ParseFraction(s string) Fraction {
	mole, deno, coef := 0, 0, 0
	denoFlag := false
	for _, c := range s {
		switch {
		case c == '\'':
			coef = mole
			mole = 0
		case c == '/':
			denoFlag = true
		case denoFlag:
			deno = deno*10 + int(c-'0')
		default:
			mole = mole*10 + int(c-'0')
		}
	}
	if denoFlag {
		return NewFraction(mole, deno, coef)
	}
	return NewFraction(mole, 1, 0)
}
