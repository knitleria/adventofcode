package main

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
)

//go:embed day9.txt
var input string

func main() {
	fmt.Println(part1(string(input)))
	fmt.Println(part2(string(input)))
}

type Edge struct {
	from string
	to   string
}

var distMap map[Edge]int
var cities map[string]struct{}

func part1(input string) int {
	prepareData(input)
	minDist := math.MaxInt
	for city := range cities {
		if res := dfs(city, make(map[string]bool), 0); res < minDist {
			minDist = res
		}
	}
	return minDist
}

func part2(input string) int {
	maxDist := 0
	for city := range cities {
		if res := dfsMax(city, make(map[string]bool), 0); res > maxDist {
			maxDist = res
		}
	}
	return maxDist
}

func prepareData(input string) {
	distMap = make(map[Edge]int)
	cities = make(map[string]struct{})
	lines := strings.Split(input, "\n")
	for _, line := range lines {
		parts := strings.Split(line, " ")
		from := parts[0]
		to := parts[2]
		dist, _ := strconv.Atoi(parts[4])

		distMap[Edge{from, to}] = dist
		distMap[Edge{to, from}] = dist

		cities[from] = struct{}{}
		cities[to] = struct{}{}
	}
}

func dfs(current string, visited map[string]bool, totalDist int) int {
	visited[current] = true
	defer delete(visited, current)
	if len(visited) == len(cities) {
		return totalDist
	}

	minDist := math.MaxInt

	for nextCity := range cities {
		if !visited[nextCity] {
			newTotal := totalDist + distMap[Edge{current, nextCity}]
			if res := dfs(nextCity, visited, newTotal); res < minDist {
				minDist = res
			}
		}
	}
	return minDist
}

func dfsMax(current string, visited map[string]bool, totalDist int) int {
	visited[current] = true
	defer delete(visited, current)
	if len(visited) == len(cities) {
		return totalDist
	}

	maxDist := 0

	for nextCity := range cities {
		if !visited[nextCity] {
			newTotal := totalDist + distMap[Edge{current, nextCity}]
			if res := dfsMax(nextCity, visited, newTotal); res > maxDist {
				maxDist = res
			}
		}
	}
	return maxDist
}
