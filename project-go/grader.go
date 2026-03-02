package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func removePrefix(line string) string {
	if idx := strings.Index(line, " "); idx >= 0 {
		return line[idx+1:]
	}
	return line
}

func checkAnswer(exercisePath, answerPath string) {
	exerciseFile, err := os.Open(exercisePath)
	if err != nil {
		fmt.Printf("Error opening exercise file: %v\n", err)
		return
	}
	defer exerciseFile.Close()

	answerFile, err := os.Open(answerPath)
	if err != nil {
		fmt.Printf("Error opening answer file: %v\n", err)
		return
	}
	defer answerFile.Close()

	exScanner := bufio.NewScanner(exerciseFile)
	anScanner := bufio.NewScanner(answerFile)

	var correctIDs, wrongIDs []int
	problemID := 0

	for anScanner.Scan() {
		if !exScanner.Scan() {
			break
		}
		problemID++
		exercise := removePrefix(exScanner.Text())
		answer := removePrefix(anScanner.Text())
		computed := evaluateInfix(exercise)
		expected := ParseFraction(answer)
		if computed.Equal(expected) {
			correctIDs = append(correctIDs, problemID)
		} else {
			wrongIDs = append(wrongIDs, problemID)
		}
	}
	for exScanner.Scan() {
		problemID++
		wrongIDs = append(wrongIDs, problemID)
	}

	gradeFile, err := os.Create("Grade.txt")
	if err != nil {
		fmt.Printf("Error creating Grade.txt: %v\n", err)
		return
	}
	defer gradeFile.Close()

	writeIDs(gradeFile, "Correct", correctIDs)
	writeIDs(gradeFile, "Wrong", wrongIDs)
	fmt.Println("Check answer done!")
}

func writeIDs(f *os.File, label string, ids []int) {
	fmt.Fprintf(f, "%s: %d(", label, len(ids))
	for i, id := range ids {
		if i > 0 {
			fmt.Fprint(f, ", ")
		}
		fmt.Fprintf(f, "%d", id)
	}
	fmt.Fprintln(f, ")")
}
