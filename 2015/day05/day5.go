package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

//go:embed day5.txt
var input string

func main() {
	fmt.Println(part1(string(input)))
	fmt.Println(part2(string(input)))
}

func part1(input string) int {
	niceCount := 0

	vovels := []rune{'a', 'e', 'i', 'o', 'u'}
	restricted := []string{"ab", "cd", "pq", "xy"}

	lines := strings.Split(input, "\n")
	for _, line := range lines {
		nice := 0
		vowelsCount := 0
		doubleLetter := false
		for i := 1; i < len(line); i++ {
			if slices.Contains(restricted, line[i-1:i+1]) {
				doubleLetter = false
				break
			}
			if strings.ContainsRune(string(vovels), rune(line[i-1])) {
				vowelsCount++
			}
			if rune(line[i-1]) == rune(line[i]) {
				doubleLetter = true
			}
		}
		if strings.ContainsRune(string(vovels), rune(line[len(line)-1])) {
			vowelsCount++
		}
		if vowelsCount >= 3 {
			nice++
		}
		if doubleLetter {
			nice++
		}
		if nice == 2 {
			niceCount++
		}
	}
	return niceCount
}

func part2(input string) int {
	niceCount := 0

	lines := strings.Split(input, "\n")
	for _, line := range lines {
		doublePair := false
		letterBetween := false
		for i := 0; i < len(line)-2; i++ {
			pair := line[i : i+2]
			if strings.Contains(line[i+2:], pair) {
				doublePair = true
			}
			if line[i] == line[i+2] {
				letterBetween = true
			}
		}
		if doublePair && letterBetween {
			niceCount++
			continue
		}
	}
	return niceCount
}
