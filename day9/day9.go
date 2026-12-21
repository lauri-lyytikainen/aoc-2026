package main

import (
	_ "embed"
	"fmt"

	"aoc-2026/utils"
)

//go:embed input.txt
var input string

func printBoard(lines []string) {
	fmt.Println("-------------------")
	for _, line := range lines {
		for _, c := range line {
			fmt.Print(string(c) + "")
		}
		fmt.Print("\n")
	}
}

func part1(board []string) int {
	// printBoard(board)
	// 1. Fill corners
	// 2. Fill all "generated" corners
	// e.g. Places next to # or other symbols
	// 3. Fill spaces between symbols
	fillBoardCorners(board)
	// printBoard(board)

	progressMade := true
	for progressMade {

		progressMade = fillSolvablePlaces(board, false)
		progressMade = fillSolvablePlaces(board, true)
	}
	// printBoard(board)

	return calculateCost(board)
}

func calculateCost(board []string) int {
	cost := 0
	for y, row := range board {
		for x, c := range row {
			var base int
			switch c {
			case '|':
				base = 2
			case '-':
				base = 3
			case 'F':
				base = 5
			case '7':
				base = 7
			case 'L':
				base = 11
			case 'J':
				base = 13
			}

			posFactor := 1 + y + x*1000

			cost += base * posFactor
		}
	}
	return cost
}

type Direction int

const (
	Up Direction = iota
	Down
	Left
	Right
)

func fillSolvablePlaces(board []string, ignoreDots bool) bool {
	progressMade := false
	for y, row := range board {
		for x, char := range row {
			if char != '.' {
				continue
			}
			cTop := canConnect(Up, board, x, y, ignoreDots)
			cLeft := canConnect(Left, board, x, y, ignoreDots)
			cRight := canConnect(Right, board, x, y, ignoreDots)
			cDown := canConnect(Down, board, x, y, ignoreDots)

			cCount := 0
			if cTop {
				cCount++
			}
			if cLeft {
				cCount++
			}
			if cRight {
				cCount++
			}
			if cDown {
				cCount++
			}

			row = board[y]
			symbol := "."

			if cCount == 2 {
				if cTop {
					if cLeft {
						symbol = "J"
					} else if cRight {
						symbol = "L"
					} else if cDown {
						symbol = "|"
					}
				} else if cDown {
					if cLeft {
						symbol = "7"
					} else if cRight {
						symbol = "F"
					}
				} else if cLeft {
					if cRight {
						symbol = "-"
					}
				}
			}
			if symbol != "." {
				progressMade = true
			}

			newRow := row[:x] + symbol + row[x+1:]
			board[y] = newRow
		}
	}
	return progressMade
}

func canConnect(direction Direction, board []string, x, y int, ignoreDots bool) bool {
	// Handle edges
	if x == 0 && direction == Left {
		return false
	}
	if x == len(board[0])-1 && direction == Right {
		return false
	}
	if y == 0 && direction == Up {
		return false
	}
	if y == len(board)-1 && direction == Down {
		return false
	}

	dx := 0
	dy := 0
	switch direction {
	case Up:
		dy = -1
	case Down:
		dy = 1
	case Left:
		dx = -1
	case Right:
		dx = 1
	}
	symbol := board[y+dy][x+dx]

	switch symbol {
	case '#':
		return false
	case 'F':
		return direction == Left || direction == Up
	case '7':
		return direction == Right || direction == Up
	case 'L':
		return direction == Left || direction == Down
	case 'J':
		return direction == Right || direction == Down
	case '|':
		return direction == Up || direction == Down
	case '-':
		return direction == Left || direction == Right
	}

	return !ignoreDots
}

func fillBoardCorners(board []string) {
	// Top left
	if board[0][0] == '.' {
		board[0] = "F" + board[0][1:]
	}
	// Top right
	if board[0][len(board[0])-1] == '.' {
		board[0] = board[0][:len(board[0])-1] + "7"
	}
	// Bottom left
	if board[len(board)-1][0] == '.' {
		board[len(board)-1] = "L" + board[len(board)-1][1:]
	}
	// Bottom right
	if board[len(board)-1][len(board[len(board)-1])-1] == '.' {
		board[len(board)-1] = board[len(board)-1][:len(board[0])-1] + "J"
	}
}

func part2(board []string) int {
	return 0
}

func main() {
	rows := utils.Lines(input)
	fmt.Println("Part 1:", part1(rows))
	fmt.Println("Part 2:", part2(rows))
}
