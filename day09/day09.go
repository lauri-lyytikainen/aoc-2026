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
			switch c {
			case 'F':
				c = '┌'
			case '7':
				c = '┐'
			case 'L':
				c = '└'
			case 'J':
				c = '┘'
			case '|':
				c = '│'
			case '-':
				c = '─'
			}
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
	fillBoardCorners(board)

	progressMade := true
	for progressMade {

		progressMade = fillSolvablePlaces(board, false)
		progressMade = fillSolvablePlaces(board, true)
	}
	// printBoard(board)

	solveRecursivly(board, 0)
	// printBoard(board)

	return calculateCost(board)
}

func solveRecursivly(board []string, index int) bool {

	w := len(board[0])
	h := len(board)
	if index >= w*h {
		return true
	}

	y := index / w
	x := index % w

	currentChar := board[y][x]
	// Skip solved
	if currentChar != '.' {
		return solveRecursivly(board, index+1)
	}

	possibleSymbols := []string{"F", "7", "J", "L", "-", "|"}
	row := board[y]
	for _, s := range possibleSymbols {
		board[y] = row[:x] + s + row[x+1:]
		if !isValidAddition(board, x, y) || boardHasLoops(board, x, y) {
			board[y] = row[:x] + "." + row[x+1:]
			continue
		}
		// printBoard(board)
		result := solveRecursivly(board, index+1)
		if result {
			return true
		}
	}
	board[y] = row[:x] + "." + row[x+1:]

	return false
}

func boardHasLoops(board []string, x, y int) bool {
	visited := make(map[int]bool)
	h := len(board)
	w := len(board[0])

	countOfWalls := 0
	for _, row := range board {
		for _, c := range row {
			if c == '#' {
				countOfWalls++
			}
		}
	}
	// Have a map of visited cells
	// Loop trough each of them
	// If not visited yet
	// Walk to next connecting cell, and repeat
	// if ended up to . no loop
	// if ended up to starting location, a loop
	// but only if the loop length is less that w * h - count of #

	index := x + y*w
	// for index := range h * w {
	// if visited[index] {
	// 	continue
	// }

	startingX := index % w
	startingY := index / w

	currentX, currentY := startingX, startingY
	// fmt.Println(currentX, currentY)

	continuing := true
	direction := Up
	loopLenght := 0

	for continuing {
		currentIndex := currentX + currentY*h
		if visited[currentIndex] {
			break
		}
		loopLenght++
		visited[currentIndex] = true
		symbol := board[currentY][currentX]
		// fmt.Println(string(symbol), "at x:", currentX, "y:", currentY)
		switch symbol {
		case 'F':
			if direction == Up {
				currentX++
				direction = Right
			} else {
				currentY++
				direction = Down
			}
		case '7':
			if direction == Up {
				currentX--
				direction = Left
			} else {
				currentY++
				direction = Down
			}
		case 'L':
			if direction == Down {
				currentX++
				direction = Right
			} else {
				currentY--
				direction = Up
			}
		case 'J':
			if direction == Down {
				currentX--
				direction = Left
			} else {
				currentY--
				direction = Up
			}
		case '|':
			if direction == Down {
				currentY++
				direction = Down
			} else {
				currentY--
				direction = Up
			}
		case '-':
			if direction == Right {
				currentX++
				direction = Right
			} else {
				currentX--
				direction = Left
			}
		case '.':
			return false
		case '#':
			return false
		}
		if currentX == startingX && currentY == startingY {
			if loopLenght != (w*h - countOfWalls) {
				return true
			}
			return false
		}
	}
	// }

	return false
}

func isValidAddition(board []string, x, y int) bool {
	symbol := board[y][x]
	cTop := canConnect(Up, board, x, y, false)
	cLeft := canConnect(Left, board, x, y, false)
	cRight := canConnect(Right, board, x, y, false)
	cDown := canConnect(Down, board, x, y, false)
	cTopNoDots := canConnect(Up, board, x, y, true)
	cLeftNoDots := canConnect(Left, board, x, y, true)
	cRightNoDots := canConnect(Right, board, x, y, true)
	cDownNoDots := canConnect(Down, board, x, y, true)
	switch symbol {
	case 'F':
		return cRight && cDown && !cLeftNoDots && !cTopNoDots
	case '7':
		return cLeft && cDown && !cRightNoDots && !cTopNoDots
	case 'J':
		return cTop && cLeft && !cDownNoDots && !cRightNoDots
	case 'L':
		return cTop && cRight && !cDownNoDots && !cLeftNoDots
	case '-':
		return cLeft && cRight && !cTopNoDots && !cDownNoDots
	case '|':
		return cTop && cDown && !cLeftNoDots && !cRightNoDots
	}

	return false
}

func main() {
	rows := utils.Lines(input)
	fmt.Println("Part 1:", part1(rows))

	fmt.Println("Part 2:", part2(rows))
}
