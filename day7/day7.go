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

type InstructionType int

const (
	CoordinateType InstructionType = iota
	OffsetType
	BetweenType
)

type Instruction struct {
	instructionType InstructionType
	position        string
	x               int
	y               int
	relationA       string
	relationB       string
}

type Coordinate struct {
	x       int
	y       int
	defined bool
}

func part1(lines []string) (int, int) {
	instructions := parseInstructions(lines)

	var startIstruction Instruction
	knownPostions := make(map[string]Coordinate)

	for _, inst := range instructions {
		if inst.position == "SHOVEL" {
			startIstruction = inst
		}
	}

	p := solve(startIstruction, knownPostions, &instructions)

	return p.x, p.y
}

func solve(
	instruction Instruction,
	knownPostions map[string]Coordinate,
	instructions *[]Instruction,
) Coordinate {
	// fmt.Println("Solving for", instruction.position, "Known", knownPostions)
	if knownPostions[instruction.position].defined {
		return knownPostions[instruction.position]
	}
	switch instruction.instructionType {
	case BetweenType:
		p1 := solve(
			findInstructionPosition(instructions, instruction.relationA),
			knownPostions,
			instructions,
		)
		p2 := solve(
			findInstructionPosition(instructions, instruction.relationB),
			knownPostions,
			instructions,
		)
		p := Coordinate{
			x: (p1.x + p2.x) / 2,
			y: (p1.y + p2.y) / 2,
		}
		// fmt.Println("Found", instruction.position, "at", p)
		return p
	case CoordinateType:
		p := Coordinate{
			x:       instruction.x,
			y:       instruction.y,
			defined: true,
		}
		knownPostions[instruction.position] = p
		// fmt.Println("Found", instruction.position, "at", p)
		return p
	case OffsetType:
		ref := solve(
			findInstructionPosition(instructions, instruction.relationA),
			knownPostions,
			instructions,
		)
		p := Coordinate{
			x:       instruction.x + ref.x,
			y:       instruction.y + ref.y,
			defined: true,
		}
		knownPostions[instruction.position] = p
		// fmt.Println("Found", instruction.position, "at", p)
		return p

	}
	return Coordinate{}
}

func findInstructionPosition(instructions *[]Instruction, target string) Instruction {
	for _, inst := range *instructions {
		if inst.position == target {
			return inst
		}
	}
	return Instruction{}
}

func parseInstructions(lines []string) []Instruction {
	instructions := []Instruction{}

	for _, line := range lines {
		splitLine := strings.Split(line, " ")
		switch len(splitLine) {
		case 4:
			coords := strings.Split(splitLine[3], ",")
			x, _ := strconv.ParseInt(coords[0], 10, 0)
			y, _ := strconv.ParseInt(coords[1], 10, 0)
			instructions = append(instructions, Instruction{
				instructionType: CoordinateType,
				position:        splitLine[0],
				x:               int(x),
				y:               int(y),
			})
		case 5:
			coords := strings.Split(splitLine[2], ",")
			dx, _ := strconv.ParseInt(coords[0], 10, 0)
			dy, _ := strconv.ParseInt(coords[1], 10, 0)
			instructions = append(instructions, Instruction{
				instructionType: OffsetType,
				position:        splitLine[0],
				x:               int(dx),
				y:               int(dy),
				relationA:       splitLine[4],
			})
		case 6:

			instructions = append(instructions, Instruction{
				instructionType: BetweenType,
				position:        splitLine[0],
				relationA:       splitLine[3],
				relationB:       splitLine[5],
			})
		}
	}
	return instructions
}

func part2(lines []string) (int, int) {
	return 0, 0
}

func main() {
	lines := utils.Lines(input)
	x1, y1 := part1(lines)
	x2, y2 := part2(lines)
	fmt.Println("Part 1:", x1, y1)
	fmt.Println("Part 2:", x2, y2)
}
