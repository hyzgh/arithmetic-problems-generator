#!/bin/bash
go build -o generator .
./generator -n 100 -r 100
./generator -e Exercises.txt -a Answers.txt
