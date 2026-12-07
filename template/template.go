package main

import (
	_ "embed"
	"fmt"

	"aoc-2026/utils"
)

//go:embed input.txt
var input string

func part1(nums []int) int {
	return 0
}

func part2(nums []int) int {
	return 0
}

func main() {
	nums := utils.Ints(input)
	fmt.Println("Part 1:", part1(nums))
	fmt.Println("Part 2:", part2(nums))
}

