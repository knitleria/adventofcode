package main

import (
	_ "embed"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

//go:embed day12.txt
var input string
var firstPassword string

func main() {
	fmt.Println(part1(string(input)))
	fmt.Println(part2(string(input)))
}

func part1(input string) int {
	lines := strings.Split(input, "\n")
	total := 0
	for _, line := range lines {
		regex := regexp.MustCompile(`-?\d+`)
		matches := regex.FindAllString(line, -1)
		for _, match := range matches {
			num, _ := strconv.Atoi(match)
			total += num
		}
	}

	return total
}

func part2(input string) int {
	return 0
}
