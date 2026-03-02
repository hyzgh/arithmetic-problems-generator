package main

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

func TestQuestionSetGenerate(t *testing.T) {
	origDir, _ := os.Getwd()
	tmpDir := t.TempDir()
	os.Chdir(tmpDir)
	defer os.Chdir(origDir)

	questionSetGenerate(50, 20)

	exercises, err := os.ReadFile("Exercises.txt")
	if err != nil {
		t.Fatalf("Exercises.txt not created: %v", err)
	}
	answers, err := os.ReadFile("Answers.txt")
	if err != nil {
		t.Fatalf("Answers.txt not created: %v", err)
	}

	exLines := countLines(string(exercises))
	anLines := countLines(string(answers))
	if exLines != 20 {
		t.Errorf("Expected 20 exercise lines, got %d", exLines)
	}
	if anLines != 20 {
		t.Errorf("Expected 20 answer lines, got %d", anLines)
	}
}

func TestCheckAnswerIntegration(t *testing.T) {
	origDir, _ := os.Getwd()
	tmpDir := t.TempDir()
	os.Chdir(tmpDir)
	defer os.Chdir(origDir)

	questionSetGenerate(50, 10)

	checkAnswer("Exercises.txt", "Answers.txt")

	grade, err := os.ReadFile("Grade.txt")
	if err != nil {
		t.Fatalf("Grade.txt not created: %v", err)
	}

	gradeStr := string(grade)
	if !strings.HasPrefix(gradeStr, "Correct: 10(") {
		t.Errorf("Expected all correct, got: %s", gradeStr)
	}
	if !strings.Contains(gradeStr, "Wrong: 0()") {
		t.Errorf("Expected no wrong answers, got: %s", gradeStr)
	}
}

func TestGenerateAndEvaluateConsistency(t *testing.T) {
	origDir, _ := os.Getwd()
	tmpDir := t.TempDir()
	os.Chdir(tmpDir)
	defer os.Chdir(origDir)

	questionSetGenerate(100, 50)

	exFile, _ := os.Open("Exercises.txt")
	defer exFile.Close()
	anFile, _ := os.Open("Answers.txt")
	defer anFile.Close()

	exScanner := bufio.NewScanner(exFile)
	anScanner := bufio.NewScanner(anFile)
	lineNum := 0

	for exScanner.Scan() && anScanner.Scan() {
		lineNum++
		exercise := removePrefix(exScanner.Text())
		answer := removePrefix(anScanner.Text())

		computed := evaluateInfix(exercise)
		expected := ParseFraction(answer)

		if !computed.Equal(expected) {
			t.Errorf("Line %d: expression %q evaluated to %s, but answer is %s",
				lineNum, exercise, computed, answer)
		}
	}
	if lineNum != 50 {
		t.Errorf("Expected 50 lines, got %d", lineNum)
	}
}

func countLines(s string) int {
	count := 0
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}
