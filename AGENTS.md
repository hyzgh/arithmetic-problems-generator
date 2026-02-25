# AGENTS.md

## Cursor Cloud specific instructions

### Project overview

This is a C++ CLI application (小学四则运算题目生成器) that generates and grades elementary arithmetic problems. No external dependencies beyond `g++` with C++11 support.

### Build & Run

All source files are in `Project/`. Build and run from that directory:

```bash
cd Project
g++ -std=c++11 main.cpp arithmeticProblemsGenerator.cpp -o a.out
```

Two modes:
- **Generate problems:** `./a.out -n <count> -r <max_number>` — writes `Exercises.txt` and `Answers.txt`
- **Grade answers:** `./a.out -e Exercises.txt -a Answers.txt` — writes `Grade.txt`

### Go version (project-go/)

The Go rewrite lives in `project-go/`. Build and run from that directory:

```bash
cd project-go
go build -o generator .
```

Same two modes as the C++ version:
- **Generate:** `./generator -n <count> -r <max_number>`
- **Grade:** `./generator -e Exercises.txt -a Answers.txt`

Lint: `go vet ./...`
Test: `go test -v ./...` (14 tests covering fractions, expressions, generation, and grading integration)

### Known issues (C++ version)

- `Project/test.sh` references `Exercise.txt` / `Answer.txt` (without 's') but the program outputs `Exercises.txt` / `Answers.txt`. Use the correct filenames when grading.
- Compilation produces one `-Wformat=` warning (format specifier mismatch for `size_type`); this is cosmetic and does not affect functionality.
- The C++ project has no formal build system (no Makefile/CMake).
- No lint or automated test framework exists for C++; manual testing via CLI is the only verification method. The Go version has proper `go test` coverage.
