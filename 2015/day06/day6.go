package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed day6.txt
var input string

func main() {
	fmt.Println(part1(string(input)))
	fmt.Println(part2(string(input)))
}

func part1(input string) int {
	grid := make([][]bool, 1000)
	for i := range grid {
		grid[i] = make([]bool, 1000)
	}
	lines := strings.Split(input, "\n")
	for _, line := range lines {
		var command string
		var coord1 [2]int
		var coord2 [2]int
		l := strings.Split(line, " ")
		if l[0] == "turn" {
			if l[1] == "on" {
				command = "turn on"
			} else {
				command = "turn off"
			}
			coords1 := strings.Split(l[2], ",")
			x1, _ := strconv.Atoi(coords1[0])
			y1, _ := strconv.Atoi(coords1[1])
			coord1 = [2]int{x1, y1}
			coords2 := strings.Split(l[4], ",")
			x2, _ := strconv.Atoi(coords2[0])
			y2, _ := strconv.Atoi(coords2[1])
			coord2 = [2]int{x2, y2}
		} else {
			command = "toggle"
			coords1 := strings.Split(l[1], ",")
			x1, _ := strconv.Atoi(coords1[0])
			y1, _ := strconv.Atoi(coords1[1])
			coord1 = [2]int{x1, y1}
			coords2 := strings.Split(l[3], ",")
			x2, _ := strconv.Atoi(coords2[0])
			y2, _ := strconv.Atoi(coords2[1])
			coord2 = [2]int{x2, y2}
		}
		for i := coord1[0]; i <= coord2[0]; i++ {
			for j := coord1[1]; j <= coord2[1]; j++ {
				switch command {
				case "turn on":
					grid[i][j] = true
				case "turn off":
					grid[i][j] = false
				case "toggle":
					grid[i][j] = !grid[i][j]
				}
			}
		}
	}

	lit := 0
	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] {
				lit++
			}
		}
	}
	return lit
}

func part2(input string) int {
	grid := make([][]int, 1000)
	for i := range grid {
		grid[i] = make([]int, 1000)
	}
	lines := strings.Split(input, "\n")
	for _, line := range lines {
		var command string
		var coord1 [2]int
		var coord2 [2]int
		l := strings.Split(line, " ")
		if l[0] == "turn" {
			if l[1] == "on" {
				command = "turn on"
			} else {
				command = "turn off"
			}
			coords1 := strings.Split(l[2], ",")
			x1, _ := strconv.Atoi(coords1[0])
			y1, _ := strconv.Atoi(coords1[1])
			coord1 = [2]int{x1, y1}
			coords2 := strings.Split(l[4], ",")
			x2, _ := strconv.Atoi(coords2[0])
			y2, _ := strconv.Atoi(coords2[1])
			coord2 = [2]int{x2, y2}
		} else {
			command = "toggle"
			coords1 := strings.Split(l[1], ",")
			x1, _ := strconv.Atoi(coords1[0])
			y1, _ := strconv.Atoi(coords1[1])
			coord1 = [2]int{x1, y1}
			coords2 := strings.Split(l[3], ",")
			x2, _ := strconv.Atoi(coords2[0])
			y2, _ := strconv.Atoi(coords2[1])
			coord2 = [2]int{x2, y2}
		}
		for i := coord1[0]; i <= coord2[0]; i++ {
			for j := coord1[1]; j <= coord2[1]; j++ {
				switch command {
				case "turn on":
					grid[i][j]++
				case "turn off":
					grid[i][j]--
					if grid[i][j] < 0 {
						grid[i][j] = 0
					}
				case "toggle":
					grid[i][j] += 2
				}
			}
		}
	}

	totalBrightness := 0
	for i := range grid {
		for j := range grid[i] {
			totalBrightness += grid[i][j]
		}
	}
	return totalBrightness
}
