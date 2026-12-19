package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"aoc-2026/utils"
)

//go:embed test.txt
var input string

func part1(lines []string) string {
	var seed string

	seed = strings.Split(lines[0], " ")[1]
	passwordStart, err := strconv.ParseInt(
		strings.Split(lines[1], " ")[2],
		10,
		0,
	)

	if err != nil {
		panic(err)
	}
	passwordLength, err := strconv.ParseInt(
		strings.Split(lines[2], " ")[2],
		10,
		0,
	)
	if err != nil {
		panic(err)
	}

	password := seed
	index := 0

	for {
		if len(password) >= int(passwordStart)+int(passwordLength) {
			break
		}

		s := password[index : 2*index+1]
		for j := len(s) - 1; j >= 0; j-- {
			password += string(s[j])
		}
		index++
	}

	return password[passwordStart-1 : passwordStart+passwordLength-1]
}

func part2(lines []string) string {
	var seed string

	seed = strings.Split(lines[0], " ")[1]
	passwordStart, err := strconv.ParseInt(
		strings.Split(lines[1], " ")[2],
		10,
		0,
	)

	if err != nil {
		panic(err)
	}
	passwordLength, err := strconv.ParseInt(
		strings.Split(lines[2], " ")[2],
		10,
		0,
	)
	if err != nil {
		panic(err)
	}

	passwordStart += 100000000000000
	password := seed
	index := 0

	for {
		if len(password) >= int(passwordStart)+int(passwordLength) {
			break
		}

		s := password[index : 2*index+1]
		for j := len(s) - 1; j >= 0; j-- {
			password += string(s[j])
		}
		index++
		fmt.Println(len(password))
	}

	return password[passwordStart-1 : passwordStart+passwordLength-1]
}

func main() {
	lines := utils.Lines(input)
	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}
