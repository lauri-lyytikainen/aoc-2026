package main

import (
	_ "embed"
	"fmt"

	"aoc-2026/utils"
)

//go:embed input.txt
var input string

func part1(nums []int) int {
	numMap := make(map[int]int)
	for i := range nums {
		numMap[nums[i]] += 1
	}

	v1 := 0
	v2 := 0
	v3 := 0
	n1 := 0
	n2 := 0
	n3 := 0

	for id := range (numMap) {
		count := numMap[id]
		if count > n1 {
			n3 = n2
			n2 = n1
			n1 = count

			v3 = v2
			v2 = v1
			v1 = id
			continue
		}
		if count > n2 {
			n3 = n2
			n2 = count

			v3 = v2
			v2 = id
			continue
		}
		if count > n3 {
			n3 = count

			v3 = id
		}

	}

	return v1 * v2 * v3
}

func part2(nums []int) int {
	numMap := make(map[int]int)
	for i := range nums {
		numMap[nums[i]] += 1
	}

	v1 := 0
	v2 := 0
	v3 := 0
	n1 := 9999
	n2 := 9999
	n3 := 9999

	for id := range (numMap) {
		count := numMap[id]
		if count < n1 {
			n3 = n2
			n2 = n1
			n1 = count

			v3 = v2
			v2 = v1
			v1 = id
			continue
		}
		if count < n2 {
			n3 = n2
			n2 = count

			v3 = v2
			v2 = id
			continue
		}
		if count < n3 {
			n3 = count

			v3 = id
		}

	}

	return v1 * v2 * v3
}

func main() {
	nums := utils.Ints(input)
	fmt.Println("Part 1:", part1(nums))
	fmt.Println("Part 2:", part2(nums))
}
