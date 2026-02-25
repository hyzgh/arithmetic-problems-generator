package main

func isOperator(s string) bool {
	return s == "+" || s == "-" || s == "x" || s == "÷"
}

func infixToPostfix(expr string) []string {
	var result []string
	var stack []string
	runes := []rune(expr)

	for i := 0; i < len(runes); {
		c := runes[i]
		switch {
		case c == ' ':
			i++
		case c == '(':
			stack = append(stack, "(")
			i++
		case c == ')':
			for len(stack) > 0 {
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				if top == "(" {
					break
				}
				result = append(result, top)
			}
			i++
		case c == '+' || c == '-':
			for len(stack) > 0 && stack[len(stack)-1] != "(" {
				result = append(result, stack[len(stack)-1])
				stack = stack[:len(stack)-1]
			}
			stack = append(stack, string(c))
			i++
		case c == 'x' || c == '÷':
			for len(stack) > 0 && (stack[len(stack)-1] == "x" || stack[len(stack)-1] == "÷") {
				result = append(result, stack[len(stack)-1])
				stack = stack[:len(stack)-1]
			}
			stack = append(stack, string(c))
			i++
		default:
			var num string
			for i < len(runes) && (runes[i] >= '0' && runes[i] <= '9' || runes[i] == '/' || runes[i] == '\'') {
				num += string(runes[i])
				i++
			}
			result = append(result, num)
		}
	}

	for len(stack) > 0 {
		result = append(result, stack[len(stack)-1])
		stack = stack[:len(stack)-1]
	}
	return result
}

func evaluatePostfix(tokens []string) Fraction {
	var stack []Fraction
	for _, tok := range tokens {
		if isOperator(tok) {
			a := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			b := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			var r Fraction
			switch tok {
			case "+":
				r = a.Add(b)
			case "-":
				r = b.Sub(a)
			case "x":
				r = a.Mul(b)
			case "÷":
				r = b.Div(a)
			}
			stack = append(stack, r)
		} else {
			stack = append(stack, ParseFraction(tok))
		}
	}
	return stack[0]
}

func evaluateInfix(expr string) Fraction {
	return evaluatePostfix(infixToPostfix(expr))
}
