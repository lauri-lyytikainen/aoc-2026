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

type Light struct {
	n               int
	connections     []int
	connectionCount int
}

func part1(lines []string) int {
	lights := make(map[int]map[int]bool)
	for _, line := range lines {
		splitLine := strings.Split(line, "-")
		light, err := strconv.ParseInt(splitLine[0], 10, 0)
		if err != nil {
			panic(err)
		}
		rest := strings.Split(splitLine[1], ",")
		var connections []int
		for _, r := range rest {
			c, err := strconv.ParseInt(r, 10, 0)
			if err != nil {
				panic(err)
			}
			connections = append(connections, int(c))
		}
		l := int(light)

		if lights[l] == nil {
			lights[l] = make(map[int]bool)
		}
		for _, c := range connections {
			lights[l][c] = true
			if lights[c] == nil {
				lights[c] = make(map[int]bool)
			}
			lights[c][l] = true
		}
	}

	var corners []int
	for l, c := range lights {
		if len(c) == 2 {
			corners = append(corners, l)
		}
	}

	for l := range lights {
		c0 := corners[0]
		c1 := corners[1]
		c2 := corners[2]

		d0 := shortestDistance(lights, l, c0)
		d1 := shortestDistance(lights, l, c1)
		d2 := shortestDistance(lights, l, c2)

		if d0 == d1 && d1 == d2 {
			return l
		}
	}



	return 0
}

func shortestDistance(
	lights map[int]map[int]bool,
	startNode int,
	endNode int,
) int {
	if startNode == endNode {
		return 0
	}

	const edgeWeight = 1

	var queue []int
	distances := make(map[int]int)

	distances[startNode] = 0
	queue = append(queue, startNode)

	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]

		neighbours := lights[next]

		for neighbour := range neighbours {
			if _, visited := distances[neighbour]; !visited {
				newDist := distances[next] + edgeWeight

				if neighbour == endNode {
					return newDist
				}

				distances[neighbour] = newDist
				queue = append(queue, neighbour)
			}
		}
	}

	return -1
}

func part2(lines []string) int {
	return 0
}

func main() {
	lines := utils.Lines(input)
	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}
