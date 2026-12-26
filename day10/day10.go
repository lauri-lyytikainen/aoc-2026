package main

import (
	_ "embed"
	"fmt"
	"strconv"

	"aoc-2026/utils"
)

//go:embed input.txt
var input string

func separateRegions(lines []string) [][]string {
	regions := [][]string{}
	indecies := []int{0}
	for rowIndex, line := range lines {
		if len(line) == 0 {
			indecies = append(indecies, rowIndex+1)
		}
	}
	indecies = append(indecies, len(lines)+1)

	for i := 1; i < len(indecies); i++ {
		a := indecies[i-1]
		b := indecies[i] - 1
		regions = append(regions, lines[a:b])
	}

	return regions
}

func printRegions(regions [][][]string) {
	for _, region := range regions {
		fmt.Println("----------")
		for _, row := range region {
			for _, c := range row {
				fmt.Print(c)
			}
			fmt.Print("\n")
		}
	}
}

func aStarForRegions(regions [][][]string) []int {

	solutionLengths := []int{}
	allSolved := false
	for !allSolved {

		for r, region := range regions {
			agentCount := 0
			foundSolutions := 0
			for y, row := range region {
				for x, c := range row {
					if c == "@" {
						agentCount++
					}
					if c != "." && c != "S" {
						continue
					}

					neighbours := getNeighbours(region, x, y)
					for _, n := range neighbours {
						nc := regions[r][n.y][n.x]
						if nc == "@" {
							regions[r][y][x] = "1"
							break
						}
						d, err := strconv.ParseInt(nc, 10, 0)
						if err == nil {
							if c == "S" {
								foundSolutions++
							} else {
								regions[r][y][x] = fmt.Sprintf("%d", d+1)
							}
						}
					}
				}
			}
			allSolved = foundSolutions == agentCount

		}
	}

	for _, region := range regions {
		regionSum := 0
		y := len(region) - 2
		for x, c := range region[y] {
			if c == "S" {
				neigbours := getNeighbours(region, x, y)

				for _, neigbour := range neigbours {
					s := region[neigbour.y][neigbour.x]
					if s == "#" {
						continue
					}
					n, err := strconv.ParseInt(s, 10, 0)
					if err == nil {
						regionSum += int(n) + 1
						break
					}
				}

			}
		}

		solutionLengths = append(solutionLengths, regionSum)
	}

	return solutionLengths
}

func part1(lines []string) int {
	regions := separateRegions(lines)
	runeRegions := stringRegionToSingleStringRegion(regions)

	solutions := aStarForRegions(runeRegions)
	prod := 1
	for _, s := range solutions {
		prod *= s
	}
	return prod
}

func stringRegionToSingleStringRegion(regions [][]string) [][][]string {
	out := [][][]string{}
	for r, region := range regions {
		// region
		out = append(out, [][]string{})
		for y, row := range region {
			// row
			out[r] = append(out[r], []string{})
			for _, c := range row {
				out[r][y] = append(out[r][y], string(c))
			}
		}
	}
	return out
}

type Coordinate struct {
	x int
	y int
}

func getNeighbours(region [][]string, x, y int) []Coordinate {
	possibleNeighbours := []Coordinate{}
	// Left
	if x > 0 {
		possibleNeighbours = append(possibleNeighbours, Coordinate{x - 1, y})
	}
	// Right
	if x < len(region[0])-1 {
		possibleNeighbours = append(possibleNeighbours, Coordinate{x + 1, y})
	}
	// Top
	if y > 0 {
		possibleNeighbours = append(possibleNeighbours, Coordinate{x, y - 1})
	}
	// Bottom
	if y < len(region)-1 {
		possibleNeighbours = append(possibleNeighbours, Coordinate{x, y + 1})
	}

	neighbours := []Coordinate{}

	for _, possibleNeighbour := range possibleNeighbours {
		if region[possibleNeighbour.y][possibleNeighbour.x] != "#" {
			neighbours = append(neighbours, possibleNeighbour)
		}
	}
	return neighbours
}

func part2(lines []string) int {
	return 0
}

func main() {
	lines := utils.Lines(input)
	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}
