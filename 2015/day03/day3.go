package main

import (
	_ "embed"
	"fmt"
)

//go:embed day3.txt
var input string
var directions map[rune][2]int = map[rune][2]int{
	'^': {0, 1},
	'v': {0, -1},
	'>': {1, 0},
	'<': {-1, 0},
}

func main() {
	fmt.Println(part1(string(input)))
	fmt.Println(part2(string(input)))
}

func part1(input string) int {
	visited := make(map[[2]int]struct{})
	visited[[2]int{0, 0}] = struct{}{}

	current := [2]int{0, 0}
	for _, direction := range input {
		delta := directions[direction]
		current[0] += delta[0]
		current[1] += delta[1]

		visited[current] = struct{}{}
	}
	return len(visited)
}

func part2(input string) int {
	visitedSanta := make(map[[2]int]struct{})
	visitedRobot := make(map[[2]int]struct{})

	visitedSanta[[2]int{0, 0}] = struct{}{}
	visitedRobot[[2]int{0, 0}] = struct{}{}

	currentSanta := [2]int{0, 0}
	currentRobot := [2]int{0, 0}

	for i, direction := range input {
		if i%2 == 0 {
			delta := directions[direction]
			currentSanta[0] += delta[0]
			currentSanta[1] += delta[1]

			visitedSanta[currentSanta] = struct{}{}
		} else {
			delta := directions[direction]
			currentRobot[0] += delta[0]
			currentRobot[1] += delta[1]

			visitedRobot[currentRobot] = struct{}{}
		}
	}

	for house := range visitedSanta {
		if _, ok := visitedRobot[house]; !ok {
			visitedRobot[house] = struct{}{}
		}
	}
	return len(visitedRobot)
}
