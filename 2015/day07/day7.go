package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed day7.txt
var input string

func main() {
	fmt.Println(part1(string(input)))
	fmt.Println(part2(string(input)))
}

type signalsMap map[string]string

var signals = make(signalsMap)

func part1(input string) int {
	lines := strings.Split(input, "\n")
	unparsed := make([]string, 0)
	for len(lines) > 0 {
		unparsed = nil
		for _, line := range lines {
			l := strings.Split(line, " ")
			if l[0] == "NOT" {
				if _, ok := signals.value(l[1]); !ok {
					unparsed = append(unparsed, line)
					continue
				}
				signal1, _ := strconv.ParseUint(signals[l[1]], 10, 16)
				signals[l[3]] = strconv.FormatUint(uint64(^uint16(signal1)), 10)
			} else if l[1] == "AND" {
				left, okLeft := signals.value(l[0])
				right, okRight := signals.value(l[2])
				if !okLeft || !okRight {
					unparsed = append(unparsed, line)
					continue
				}
				signals[l[4]] = strconv.FormatUint(uint64(left&right), 10)
			} else if l[1] == "OR" {
				left, okLeft := signals.value(l[0])
				right, okRight := signals.value(l[2])
				if !okLeft || !okRight {
					unparsed = append(unparsed, line)
					continue
				}
				signals[l[4]] = strconv.FormatUint(uint64(left|right), 10)
			} else if l[1] == "LSHIFT" {
				left, okLeft := signals.value(l[0])
				right, okRight := signals.value(l[2])
				if !okLeft || !okRight {
					unparsed = append(unparsed, line)
					continue
				}
				signals[l[4]] = strconv.FormatUint(uint64(left<<right), 10)
			} else if l[1] == "RSHIFT" {
				left, okLeft := signals.value(l[0])
				right, okRight := signals.value(l[2])
				if !okLeft || !okRight {
					unparsed = append(unparsed, line)
					continue
				}
				signals[l[4]] = strconv.FormatUint(uint64(left>>right), 10)
			} else if l[1] == "->" {
				left, okLeft := signals.value(l[0])
				if !okLeft {
					unparsed = append(unparsed, line)
					continue
				}
				signals[l[2]] = strconv.FormatUint(uint64(left), 10)
			} else {
				continue
			}

		}
		lines = unparsed
		if len(unparsed) == 0 {
			break
		}
	}

	signal, _ := strconv.ParseUint(signals["a"], 10, 16)
	return int(signal)
}

func part2(input string) int {
	oldA := signals["a"]
	clear(signals)
	lines := strings.Split(input, "\n")
	unparsed := make([]string, 0)
	for len(lines) > 0 {
		unparsed = nil
		for _, line := range lines {
			l := strings.Split(line, " ")
			if (l[0] == "b" || l[2] == "b") && l[1] == "->" {
				signals["b"] = oldA
				continue
			}
			if l[0] == "NOT" {
				if _, ok := signals.value(l[1]); !ok {
					unparsed = append(unparsed, line)
					continue
				}
				signal1, _ := strconv.ParseUint(signals[l[1]], 10, 16)
				signals[l[3]] = strconv.FormatUint(uint64(^uint16(signal1)), 10)
			} else if l[1] == "AND" {
				left, okLeft := signals.value(l[0])
				right, okRight := signals.value(l[2])
				if !okLeft || !okRight {
					unparsed = append(unparsed, line)
					continue
				}
				signals[l[4]] = strconv.FormatUint(uint64(left&right), 10)
			} else if l[1] == "OR" {
				left, okLeft := signals.value(l[0])
				right, okRight := signals.value(l[2])
				if !okLeft || !okRight {
					unparsed = append(unparsed, line)
					continue
				}
				signals[l[4]] = strconv.FormatUint(uint64(left|right), 10)
			} else if l[1] == "LSHIFT" {
				left, okLeft := signals.value(l[0])
				right, okRight := signals.value(l[2])
				if !okLeft || !okRight {
					unparsed = append(unparsed, line)
					continue
				}
				signals[l[4]] = strconv.FormatUint(uint64(left<<right), 10)
			} else if l[1] == "RSHIFT" {
				left, okLeft := signals.value(l[0])
				right, okRight := signals.value(l[2])
				if !okLeft || !okRight {
					unparsed = append(unparsed, line)
					continue
				}
				signals[l[4]] = strconv.FormatUint(uint64(left>>right), 10)
			} else if l[1] == "->" {
				left, okLeft := signals.value(l[0])
				if !okLeft {
					unparsed = append(unparsed, line)
					continue
				}
				signals[l[2]] = strconv.FormatUint(uint64(left), 10)
			} else {
				continue
			}

		}
		lines = unparsed
		if len(unparsed) == 0 {
			break
		}
	}

	signal, _ := strconv.ParseUint(signals["a"], 10, 16)
	return int(signal)

}

func (m signalsMap) value(token string) (uint16, bool) {
	parsed, err := strconv.ParseUint(token, 10, 16)
	if err != nil {
		if _, ok := m[token]; ok {
			parsed, _ = strconv.ParseUint(m[token], 10, 16)
		} else {
			return 0, false
		}
	}
	return uint16(parsed), true
}
