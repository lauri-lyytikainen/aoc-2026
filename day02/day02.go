package main

import (
	_ "embed"
	"fmt"
	"iter"
	"maps"
	"strings"
)

//go:embed input.txt
var input string

func part1(program string) int {
	sequence := "roygbvroygbv"
	currentSequencePos := 0
	distance := 0

	for _, char := range program {
		if char == '\n' {
			break
		}
		var diff = 0
		if char == rune(sequence[distance%6]) {
			diff = 6
		} else {

			diff = strings.Index(sequence[(distance%6):], string(char))
		}
		distance += diff

		currentSequencePos = (currentSequencePos + diff) % 6

	}

	return distance
}

func part2(program string) int {
	distance := 0

	availableMoves := make(map[string]int)

	for _, char := range program {
		if char == '\n' {
			continue
		}
		availableMoves[string(char)] += 1
	}

	for {
		if len(availableMoves) == 0 {
			break
		}

		move, diff := findBestMove(maps.Keys(availableMoves), distance)

		var distanceGained = 0
		if availableMoves[move] > 1 {
			distanceGained = diff + 6*(availableMoves[move]-1)
		} else {
			distanceGained = diff
		}
		distance += distanceGained

		maps.DeleteFunc(availableMoves, func(k string, v int) bool {
			return k == move
		})
	}

	return distance
}

func findBestMove(possibleMoves iter.Seq[string], distance int) (string, int) {
	sequence := "roygbvroygbv"
	var bestMove = ""
	var maxDist = 0
	for move := range possibleMoves {
		if move == string(sequence[distance%6]) {
			return move, 6
		}
		dist := strings.Index(sequence[(distance%6):], move)
		if dist > maxDist {
			maxDist = dist
			bestMove = move
		}
	}

	return bestMove, maxDist
}

func main() {
	program := input
	fmt.Println("Part 1:", part1(program))
	fmt.Println("Part 2:", part2(program))
}
