package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"aoc-2026/utils"
)

//go:embed input.txt
var input string

func part1(codes []string) int {
	commandCount := 0
	for _, code := range codes {
		commands, _ := solveCommands("", code, 0)
		println("Solution for", code, commands)
		commandCount += len(commands)

	}
	return commandCount
}

func solveCommands(currentAttempt string, target string, position int) (string, bool) {
	// fmt.Println("att:", currentAttempt, "tar:", target, "pos:", position)
	// targetLength := len(target)
	// if position == targetLength {
	// 	return currentAttempt, false
	// }

	allowedRunes := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	// If we have a solution, return
	if attemptCanBeRepeated(currentAttempt, target) {
		// fmt.Println("Found answer:", currentAttempt)
		return currentAttempt, true
	}
	// If there is a trivial solution
	if slices.Contains(allowedRunes, rune(target[position])) {
		// fmt.Println("Found a trivial step:", string(target[position]))
		return solveCommands(currentAttempt+string(target[position]), target, position+1)
	}
	// We have a wildcard
	shortestAttempt := ""
	shortestLen := 999
	for _, r := range allowedRunes {
		// fmt.Println("Wildcard")
		attempt, ans := solveCommands(currentAttempt+string(r), target, position+1)
		if ans && len(attempt) < shortestLen {
			shortestAttempt = attempt
			shortestLen = len(attempt)
		}
	}
	return shortestAttempt, true
}

func attemptCanBeRepeated(attempt string, target string) bool {
	attemptLen := len(attempt)
	if attemptLen == 0 || attemptLen > len(target) {
		return false
	}
	for index := range target {
		a := target[index]
		b := attempt[index%attemptLen]
		if a != b && a != '?' {
			return false
		}
	}
	return true
}

func part2(codes []string) int {
	code := strings.Join(codes, "")
	var unique = make(map[rune]int) // Use a map as Go doesn't have a Set
	var colors = make(map[int]rune)
	for index, r := range code {
		if r == '?' {
			continue
		}
		unique[r] += 1
		colors[index] = r
	}

	// Try every possible length of solution
	for l := max(len(unique), 1); l <= len(code)+1; l++ {
		// Attempt is 'xxxxx...x' at the start
		attempt := make([]rune, l)
		for i := range attempt {
			attempt[i] = 'x'
		}
		canExist := true
		for index, char := range colors {
			index = index % l
			if attempt[index] == 'x' {
				attempt[index] = char
			}
			if rune(attempt[index]) != char {
				canExist = false
				break
			}
		}
		if canExist {
			return l
		}
	}
	return 0
}

func main() {
	codes := utils.Lines(input)
	fmt.Println("Part 1:", part1(codes))
	fmt.Println("Part 2:", part2(codes))
}
