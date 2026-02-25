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

### Known issues

- `Project/test.sh` references `Exercise.txt` / `Answer.txt` (without 's') but the program outputs `Exercises.txt` / `Answers.txt`. Use the correct filenames when grading.
- Compilation produces one `-Wformat=` warning (format specifier mismatch for `size_type`); this is cosmetic and does not affect functionality.
- The project has no formal build system (no Makefile/CMake). The build command above is the canonical way to compile.
- No lint or automated test framework exists; manual testing via CLI is the only verification method.
