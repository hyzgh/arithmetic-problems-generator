package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

var operators = [4]byte{'+', '-', '*', '/'}

func addBrackets(s string) string {
	type opInfo struct {
		pri int
		pos int
	}
	pri := map[byte]int{'+': 1, '-': 1, '*': 2, '/': 2}
	var ops []opInfo

	for i := 0; i < len(s); i++ {
		if s[i] == '+' || s[i] == '-' || s[i] == '*' || s[i] == '/' {
			if i > 0 && i < len(s)-1 && s[i-1] == ' ' && s[i+1] == ' ' {
				ops = append(ops, opInfo{pri[s[i]], i})
			}
		}
	}
	for i := 1; i < len(ops); i++ {
		if ops[i].pri > ops[i-1].pri {
			s = "(" + s[:ops[i].pos-1] + ")" + s[ops[i].pos-1:]
			break
		}
	}
	return s
}

func toDisplayFormat(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '*' {
			b.WriteByte('x')
		} else if s[i] == '/' && i > 0 && s[i-1] == ' ' {
			b.WriteString("÷")
		} else {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func questionSetGenerate(limit, number int) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	expressions := make(map[string]bool)
	var exercises []string
	var answers []Fraction
	zero := NewFraction(0, 1, 0)

	for attempts := 0; len(expressions) < number && attempts < 1000000; attempts++ {
		prevSize := len(expressions)
		opCount := rng.Intn(3) + 1 // 1-3 operators
		a := make([]Fraction, opCount+1)
		ops := make([]byte, opCount+1)

		for i := 0; i <= opCount; i++ {
			deno := rng.Intn(limit)
			if deno < 1 {
				deno = 1
			}
			mole := rng.Intn(deno)
			coef := rng.Intn(limit)
			a[i] = NewFraction(mole, deno, coef)
			if i > 0 {
				ops[i] = operators[rng.Intn(4)]
			}
		}

		if a[0].Less(a[1]) {
			a[0], a[1] = a[1], a[0]
		}

		var exp strings.Builder
		res := NewFraction(0, 1, 0)
		valid := true

		for i := 0; i <= opCount; i++ {
			if i > 0 {
				switch ops[i] {
				case '+':
					res = res.Add(a[i])
				case '-':
					res = res.Sub(a[i])
				case '*':
					res = res.Mul(a[i])
				case '/':
					if a[i].Equal(zero) {
						valid = false
					} else {
						res = res.Div(a[i])
					}
				}
				if !valid {
					break
				}
				fmt.Fprintf(&exp, " %c ", ops[i])
			} else {
				res = res.Add(a[i])
			}
			exp.WriteString(a[i].String())
			if res.IsNegative() {
				valid = false
				break
			}
		}

		if valid {
			expStr := exp.String()
			if !expressions[expStr] {
				expressions[expStr] = true
				if len(expressions) > prevSize {
					exercises = append(exercises, addBrackets(expStr))
					answers = append(answers, res)
				}
			}
		}
	}

	if len(exercises) < number {
		fmt.Printf("生成 %d 道题目失败!给定参数r= %d 太小,只生成了 %d 道题目\n",
			number, limit, len(exercises))
	} else {
		fmt.Printf("生成 %d 道题目成功!\n", number)
	}

	ef, err := os.Create("Exercises.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating Exercises.txt: %v\n", err)
		return
	}
	defer ef.Close()
	for i, e := range exercises {
		fmt.Fprintf(ef, "%d. %s\n", i+1, toDisplayFormat(e))
	}

	af, err := os.Create("Answers.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating Answers.txt: %v\n", err)
		return
	}
	defer af.Close()
	for i, a := range answers {
		fmt.Fprintf(af, "%d. %s\n", i+1, a.String())
	}
}
