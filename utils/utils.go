package utils

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ReadFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open file %s: %v\n", path, err)
		os.Exit(1)
	}
	return strings.TrimRight(string(data), "\n")
}

func Lines(input string) []string {
	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.TrimRight(input, "\n")
	if input == "" {
		return nil
	}
	return strings.Split(input, "\n")
}

func Ints(input string) []int {
	var nums []int
	for _, line := range Lines(input) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		nums = append(nums, Atoi(line))
	}
	return nums
}

func Atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		fmt.Fprintf(os.Stderr, "bad int %q: %v\n", s, err)
		os.Exit(1)
	}
	return n
}
