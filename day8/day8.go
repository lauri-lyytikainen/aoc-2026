package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"aoc-2026/utils"
)

//go:embed input.txt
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

	var pw strings.Builder
	for i := range passwordLength {
		pw.WriteString((string(seed[indexOfSeedInPosition(
			int(passwordStart+i),
			len(seed),
		)])))
	}

	return pw.String()
}

func indexOfSeedInPosition(pos, seedLength int) int {

	if pos <= seedLength {
		return pos - 1
	}
	prevStep := stepThatAddedPosition(pos, seedLength)

	k := pos - stringLengthAfterStep(prevStep-1, seedLength)

	k = 2*(prevStep) - 1 - k
	if k < seedLength {
		return k
	}

	return indexOfSeedInPosition(k+1, seedLength)
}

func stringLengthAfterStep(step, seedLength int) int {
	return seedLength + (step*(step+1))/2
}

func stepThatAddedPosition(position, seedLength int) int {
	if position <= seedLength {
		return 0
	}

	for i := 1; i > 0; i++ {
		if stringLengthAfterStep(i, seedLength) >= position {
			return i
		}
	}

	return 0
}

func main() {
	lines := utils.Lines(input)
	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}
