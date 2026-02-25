package main

import (
	"fmt"
	"os"
)

func isLegalFlag(s string) bool {
	return len(s) == 2 && s[0] == '-' &&
		(s[1] == 'n' || s[1] == 'r' || s[1] == 'e' || s[1] == 'a')
}

func checkIllegalCombination(args []string, mode map[byte]bool) bool {
	for i := 1; i < len(args); i++ {
		if args[i][0] == '-' {
			if isLegalFlag(args[i]) {
				mode[args[i][1]] = true
			} else {
				return true
			}
		}
	}
	if (mode['n'] || mode['r']) && (mode['e'] || mode['a']) {
		return true
	}
	if mode['n'] && mode['r'] {
		return false
	}
	if mode['e'] && mode['a'] {
		return false
	}
	return true
}

func extractNumbers(args []string) (exerciseNumber, maxNumber int, ok bool) {
	for i := 1; i < len(args); i++ {
		if args[i] == "-n" {
			i++
			if i >= len(args) {
				return 0, 0, false
			}
			for _, c := range args[i] {
				if c < '0' || c > '9' {
					return 0, 0, false
				}
				exerciseNumber = exerciseNumber*10 + int(c-'0')
			}
		} else if args[i] == "-r" {
			i++
			if i >= len(args) {
				return 0, 0, false
			}
			for _, c := range args[i] {
				if c < '0' || c > '9' {
					return 0, 0, false
				}
				maxNumber = maxNumber*10 + int(c-'0')
			}
		}
	}
	if exerciseNumber <= 0 || maxNumber <= 0 {
		return 0, 0, false
	}
	return exerciseNumber, maxNumber, true
}

func extractFiles(args []string) (exercisePath, answerPath string, ok bool) {
	for i := 1; i < len(args); i++ {
		if args[i] == "-e" {
			i++
			if i >= len(args) {
				return "", "", false
			}
			if f, err := os.Open(args[i]); err != nil {
				return "", "", false
			} else {
				f.Close()
			}
			exercisePath = args[i]
		} else if args[i] == "-a" {
			i++
			if i >= len(args) {
				return "", "", false
			}
			if f, err := os.Open(args[i]); err != nil {
				return "", "", false
			} else {
				f.Close()
			}
			answerPath = args[i]
		}
	}
	return exercisePath, answerPath, true
}

func main() {
	args := os.Args
	if len(args) == 1 {
		fmt.Println("No parameter input, please check your input.")
		os.Exit(1)
	}

	mode := make(map[byte]bool)
	if checkIllegalCombination(args, mode) {
		fmt.Println("Illegal parameter combination, please check your input.")
		os.Exit(1)
	}

	if mode['n'] {
		n, r, ok := extractNumbers(args)
		if !ok {
			fmt.Println("Illegal number, please check your input.")
			os.Exit(1)
		}
		questionSetGenerate(r, n)
	} else {
		ePath, aPath, ok := extractFiles(args)
		if !ok {
			fmt.Println("Illegal file, please check your input.")
			os.Exit(1)
		}
		checkAnswer(ePath, aPath)
	}
}
