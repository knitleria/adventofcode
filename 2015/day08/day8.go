package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed day8.txt
var input string

func main() {
	fmt.Println(part1(string(input)))
	fmt.Println(part2(string(input)))
}

func part1(input string) int {
	lines := strings.Split(input, "\n")
	numOfChars := 0
	numOfValues := 0

	for _, line := range lines {
		numOfChars += len(line)
		for i := 1; i < len(line)-1; i++ {
			numOfValues++
			if line[i] != '\\' {
				continue
			}
			if line[i+1] == 'x' {
				i += 3
			} else {
				i += 1
			}
		}
	}

	return numOfChars - numOfValues

}

func part2(input string) int {
	lines := strings.Split(input, "\n")
	numOfEncoded := 0
	numOfOriginal := 0

	for _, line := range lines {
		//numOfEncoded := strconv.Quote(line) - standard library function
		numOfOriginal += len(line)
		diff := 2 // quotes
		for i := 0; i < len(line); i++ {
			if line[i] == '\\' || line[i] == '"' {
				diff++
			}
		}
		numOfEncoded += len(line) + diff
	}

	return numOfEncoded - numOfOriginal
}
