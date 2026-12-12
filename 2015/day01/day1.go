package main

import (
	_ "embed"
	"fmt"
)

//go:embed day1.txt
var input string

func main() {
	fmt.Println(part1(string(input)))
	fmt.Println(part2(string(input)))
}

func part1(input string) int {
	floor := 0

	for _, char := range input {
		if char == '(' {
			floor++
		} else {
			floor--
		}
	}

	return floor
}

func part2(input string) int {
	floor := 0

	for i, char := range input {
		if char == '(' {
			floor++
		} else {
			floor--
			if floor == -1 {
				return i + 1
			}
		}
	}
	return 0
}
