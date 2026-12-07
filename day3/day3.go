package main

import (
	_ "embed"
	"fmt"

	"aoc-2026/utils"
)

//go:embed input.txt
var input string

func part1(trees []string) int {
	squares := 0
	mapSize := len(trees)

	for y, row := range trees {
		for x, tile := range row {
			if tile != '#' {
				continue
			}
			indecies := getRowTreeIndexes(row[x:], x)
			for _, index := range indecies {
				d := index - x
				if d == 0 {
					continue
				}

				rowsBelow := mapSize - y - 1
				if rowsBelow < 1 || rowsBelow < d {
					continue
				}

				if trees[y+d][x] == '#' && trees[y+d][x+d] == '#' {
					squares += 1
				}
			}
		}

	}
	return squares
}

func getRowTreeIndexes(row string, xOffset int) []int {
	if len(row) == 0 {
		return []int{}
	}

	indecies := []int{}

	for index := range row {
		if row[index] == '#' {
			indecies = append(indecies, index+xOffset)
		}
	}
	return indecies
}

func part2(trees []string) int {
	squares := 0
	mapSize := len(trees)

	// Straight squares
	for y, row := range trees {
		for x, tile := range row {
			if tile != '#' {
				continue
			}
			indecies := getRowTreeIndexes(row[x:], x)
			for _, index := range indecies {
				d := index - x
				if d == 0 {
					continue
				}

				rowsBelow := mapSize - y - 1
				if rowsBelow < 1 || rowsBelow < d {
					continue
				}

				if trees[y+d][x] == '#' && trees[y+d][x+d] == '#' {
					squares += 1
				}
			}
		}
	}

	// Diagonal Part

	for y1, row := range trees {
		for x1, tile := range row {
			if tile != '#' || x1 == 0 || x1 == mapSize-1 {
				continue
			}
			for y2, row := range trees[y1+1:] {
				for x2, tile := range row[x1+1:] {
					if tile != '#' {
						continue
					}
					dx := (x2 + x1 + 1) - x1
					dy := (y2 + y1 + 1) - y1

					// We have found top tree and the right most tree
					// Now see if the bottom left and bottom are found

					leftX := x1 - dy
					leftY := y1 + dx

					if leftX < 0 || leftY > (mapSize-1) {
						continue
					}

					if trees[leftY][leftX] == '#' {
						// Found left, check bottom
						bottomX := leftX + dx
						bottomY := leftY + dy
						if bottomY > (mapSize - 1) {
							continue
						}
						if trees[bottomY][bottomX] == '#' {
							squares += 1
						}
					}
				}
			}
		}
	}

	return squares
}

func main() {
	trees := utils.Lines(input)
	fmt.Println("Part 1:", part1(trees))
	fmt.Println("Part 2:", part2(trees))
}
