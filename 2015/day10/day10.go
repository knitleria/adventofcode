package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed day10.txt
var input string

func main() {
	fmt.Println(part1(string(input)))
	fmt.Println(part2(string(input)))
}

func part1(input string) int {
	var sb strings.Builder
	for i := 0; i < 40; i++ {
		for i := 0; i < len(input); i++ {
			count := 0
			for i+1 < len(input) && input[i] == input[i+1] {
				count++
				i++
			}
			sb.WriteString(strconv.Itoa(count + 1))
			sb.WriteString(string(input[i]))
			count = 0
		}
		input = sb.String()
		sb.Reset()

	}
	return len(input)
}

func part2(input string) int {
	var sb strings.Builder
	for i := 0; i < 50; i++ {
		for i := 0; i < len(input); i++ {
			count := 0
			for i+1 < len(input) && input[i] == input[i+1] {
				count++
				i++
			}
			sb.WriteString(strconv.Itoa(count + 1))
			sb.WriteString(string(input[i]))
			count = 0
		}
		input = sb.String()
		sb.Reset()

	}
	return len(input)
}
