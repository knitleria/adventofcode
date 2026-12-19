package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed day11.txt
var input string
var firstPassword string

func main() {
	fmt.Println(part1(string(input)))
	fmt.Println(part2(string(input)))
}

func part1(input string) string {
	firstPassword = input

	for !valid(firstPassword) {
		firstPassword = next(firstPassword)
	}
	return firstPassword
}

func part2(input string) string {
	input = next(firstPassword)
	for !valid(input) {
		input = next(input)
	}
	return input
}

func valid(password string) bool {
	sequence := false
	doubleLetter := 0
	if strings.Contains(password, "i") || strings.Contains(password, "o") || strings.Contains(password, "l") {
		return false
	}

	for i := 0; i < len(password)-2; i++ {
		if password[i]+1 == password[i+1] && password[i+1]+1 == password[i+2] {
			sequence = true
		}
	}

	for i := 1; i < len(password); i++ {
		if password[i-1] == password[i] {
			doubleLetter++
			i++
		}
	}

	return sequence && doubleLetter >= 2
}

func next(password string) string {
	b := []byte(password)
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] == 'z' {
			b[i] = 'a'
		} else {
			b[i]++
			break
		}
	}
	return string(b)
}
