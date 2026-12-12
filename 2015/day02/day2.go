package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed day2.txt
var input string

func main() {
	fmt.Println(part1(string(input)))
	fmt.Println(part2(string(input)))
}

func part1(input string) int {
	lines := strings.Split(input, "\n")
	totalPaper := 0

	for _, line := range lines {
		dimensions := strings.Split(line, "x")
		l, _ := strconv.Atoi(dimensions[0])
		w, _ := strconv.Atoi(dimensions[1])
		h, _ := strconv.Atoi(dimensions[2])

		sm1, sm2 := smallestDimensions(l, w, h)
		minSide := sm1 * sm2
		requiredPaper := 2*l*w + 2*w*h + 2*h*l + minSide
		totalPaper += requiredPaper
	}

	return totalPaper
}

func part2(input string) int {
	lines := strings.Split(input, "\n")

	totalRibbon := 0
	for _, line := range lines {
		dimensions := strings.Split(line, "x")
		l, _ := strconv.Atoi(dimensions[0])
		w, _ := strconv.Atoi(dimensions[1])
		h, _ := strconv.Atoi(dimensions[2])

		sm1, sm2 := smallestDimensions(l, w, h)
		smallestPerimeter := 2 * (sm1 + sm2)
		volume := l * w * h

		requiredRibbon := smallestPerimeter + volume
		totalRibbon += requiredRibbon
	}

	return totalRibbon
}

func smallestDimensions(l, w, h int) (int, int) {
	sl := []int{l, w, h}
	slices.Sort(sl)
	return sl[0], sl[1]
}
