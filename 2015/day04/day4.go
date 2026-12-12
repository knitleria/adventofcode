package main

import (
	"bytes"
	"crypto/md5"
	_ "embed"
	"fmt"
	"strconv"
)

//go:embed day4.txt
var input string

func main() {
	fmt.Println(part1(string(input))) //%x	base 16, with lower-case letters for a-f
	fmt.Println(part2(string(input)))
}

func part1(input string) int {
	data := []byte(input)
	var buffer bytes.Buffer
	i := 0
	for {
		buffer.Reset()
		buffer.WriteString(input)
		buffer.WriteString(strconv.Itoa(i))
		data = buffer.Bytes()
		hash := md5.Sum(data)

		/* hexadecimal = 16
		each byte is 2 digits, so we need to check 3 first bytes
		byte 0 is 00, byte 1 is 00, byte 2 is 0smth. for byte 2 we need only LEFT, and the left is 0 when it's less than 16 */
		if hash[0] == 0 && hash[1] == 0 && hash[2] < 16 {
			return i
		}
		i++
	}
}

func part2(input string) int {
	data := []byte(input)
	var buffer bytes.Buffer
	i := 0
	for {
		buffer.Reset()
		buffer.WriteString(input)
		buffer.WriteString(strconv.Itoa(i))
		data = buffer.Bytes()
		hash := md5.Sum(data)

		/* hexadecimal = 16
		each byte is 2 digits, so we need to check 3 first bytes
		byte 0 is 00, byte 1 is 00, byte 2 is 00 */
		if hash[0] == 0 && hash[1] == 0 && hash[2] == 0 {
			return i
		}
		i++
	}
}
