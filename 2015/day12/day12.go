package main

import (
	_ "embed"
	"encoding/json"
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
	var data any
	err := json.Unmarshal([]byte(input), &data)
	if err != nil {
		return 0
	}
	return sumNode(data)
}

func sumNode(node any) int {
	switch v := node.(type) {
	case (float64):
		return int(v)
	case []any:
		total := 0
		for _, v := range v {
			total += sumNode(v)
		}
		return total
	case map[string]any:
		for _, val := range v {
			if s, ok := val.(string); ok && s == "red" {
				return 0
			}
		}
		total := 0
		for _, val := range v {
			total += sumNode(val)
		}
		return total

	default:
		return 0
	}
}
