package main

import (
	_ "embed"
	"fmt"
	"maps"
	"math"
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

func parseEquations(instructions []Instruction) ([]Equation, []Equation) {
	xEquations := []Equation{}
	yEquations := []Equation{}

	for _, i := range instructions {
		xTerms := make(map[string]float64)
		yTerms := make(map[string]float64)

		switch i.instructionType {
		case CoordinateType:
			xTerms[i.position] += 1
			yTerms[i.position] += 1
			xEq := Equation{
				terms:    xTerms,
				constant: float64(i.x),
			}
			yEq := Equation{
				terms:    yTerms,
				constant: float64(i.y),
			}
			xEquations = append(xEquations, xEq)
			yEquations = append(yEquations, yEq)
		case OffsetType:
			xTerms[i.position] += 1
			xTerms[i.relationA] += -1
			yTerms[i.position] += 1
			yTerms[i.relationA] += -1
			xEq := Equation{
				terms:    xTerms,
				constant: float64(i.x),
			}
			yEq := Equation{
				terms:    yTerms,
				constant: float64(i.y),
			}
			xEquations = append(xEquations, xEq)
			yEquations = append(yEquations, yEq)
		case BetweenType:
			xTerms[i.position] += 2
			xTerms[i.relationA] += -1
			xTerms[i.relationB] += -1
			yTerms[i.position] += 2
			yTerms[i.relationA] += -1
			yTerms[i.relationB] += -1
			xEq := Equation{
				terms:    xTerms,
				constant: 0,
			}
			yEq := Equation{
				terms:    yTerms,
				constant: 0,
			}
			xEquations = append(xEquations, xEq)
			yEquations = append(yEquations, yEq)
		}
	}

	return xEquations, yEquations
}

type Equation struct {
	terms    map[string]float64
	constant float64
}

func eliminate(equations []Equation) map[string]*Equation {
	solved := make(map[string]*Equation)
	for i := range equations {
		e := &equations[i]
		toSubtitute := []string{}

		// Step 1
		for term := range e.terms {
			_, ok := solved[term]
			if ok {
				toSubtitute = append(toSubtitute, term)
			}
		}
		for _, name := range toSubtitute {
			subtract(e, solved[name], e.terms[name])
		}

		// Step 2
		if len(e.terms) == 0 {
			if math.Abs(e.constant) < 0.000000001 {
				continue
			} else {
				panic("inconsistant equaion 0 = constant")
			}
		}

		// Step 3
		var pivot string
		for term := range e.terms {
			pivot = term
			break
		}
		normalize(e, pivot)
		for _, eq := range solved {
			c, ok := eq.terms[pivot]
			if !ok {
				continue
			}
			subtract(eq, e, c)
		}

		solved[pivot] = e
	}

	return solved
}

func normalize(eq *Equation, pivot string) {
	first := eq.terms[pivot]
	if first == 0 {
		return
	}
	for t := range eq.terms {
		eq.terms[t] /= first
	}
	eq.constant /= first
}

func subtract(target, source *Equation, c float64) {
	for k, v := range source.terms {
		target.terms[k] -= c * v
	}

	target.constant -= c * source.constant

	maps.DeleteFunc(target.terms, func(term string, value float64) bool {
		return math.Abs(value) < 0.000000001
	})
}

func part2(lines []string) (int, int) {
	instructions := parseInstructions(lines)
	xEquations, yEquations := parseEquations(instructions)

	solvedX := eliminate(xEquations)
	solvedY := eliminate(yEquations)

	return int(solvedX["X"].constant), int(solvedY["X"].constant)
}

func main() {
	lines := utils.Lines(input)
	x1, y1 := part1(lines)
	x2, y2 := part2(lines)
	fmt.Println("Part 1:", x1, y1)
	fmt.Println("Part 2:", x2, y2)
}
