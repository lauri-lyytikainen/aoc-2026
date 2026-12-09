package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

type ButtonType int

const (
	NumberButton ButtonType = iota
	MultButton
	DivideButton
	SetButton
	OctButton
	BkspButton
)

type Button struct {
	buttonType ButtonType
	n          int
	k          int
}

func part1(buttonString string) int {
	buttons := parseButtons(buttonString)
	uniqueNumbers := make(map[int]bool)

	for _, b1 := range buttons {
		n1 := applyButtonToNumber(0, b1)
		for _, b2 := range buttons {
			n2 := applyButtonToNumber(n1, b2)
			for _, b3 := range buttons {
				n3 := applyButtonToNumber(n2, b3)
				uniqueNumbers[n3] = true
			}
		}
	}

	sum := 0

	for n := range uniqueNumbers {
		sum += n
	}

	return sum
}

func applyButtonToNumber(number int, button Button) int {
	switch button.buttonType {
	case NumberButton:
		return 10*number + button.n
	case MultButton:
		return number * button.n
	case DivideButton:
		return number / button.n
	case SetButton:
		i, err := strconv.ParseInt(
			strings.ReplaceAll(
				strconv.Itoa(number),
				strconv.Itoa(button.n),
				strconv.Itoa(button.k),
			), 10, 0,
		)
		if err != nil {
			panic(err)
		}
		return int(i)
	case OctButton:
		i, err := strconv.ParseInt(fmt.Sprintf("%o", number), 10, 0)
		if err != nil {
			panic(err)
		}
		return int(i)
	case BkspButton:
		return number / 10
	}
	return 0
}

func parseButtons(buttonString string) []Button {
	buttons := []Button{}
	splitButtons := strings.SplitSeq(buttonString, " ")
	for b := range splitButtons {
		b, _ = strings.CutPrefix(strings.TrimSpace(b), "[")
		b, _ = strings.CutSuffix(b, "]")
		switch len(b) {
		case 1:
			n, err := strconv.ParseInt(b, 10, 0)
			if err != nil {
				panic(err)
			}
			buttons = append(buttons, Button{
				buttonType: NumberButton,
				n:          int(n),
			})
		case 2:
			switch b[0] {
			case '*':
				n, err := strconv.ParseInt(strings.Trim(b, "*"), 10, 0)
				if err != nil {
					panic(err)
				}
				buttons = append(buttons, Button{
					buttonType: MultButton,
					n:          int(n),
				})
			case '/':
				n, err := strconv.ParseInt(strings.Trim(b, "/"), 10, 0)
				if err != nil {
					panic(err)
				}
				buttons = append(buttons, Button{
					buttonType: DivideButton,
					n:          int(n),
				})
			}
		case 3:
			buttons = append(buttons, Button{
				buttonType: OctButton,
			})
		case 4:
			if b[0] == 'b' {
				buttons = append(buttons, Button{
					buttonType: BkspButton,
				})
			} else {
				ns, ks, _ := strings.Cut(b, "->")
				n, err := strconv.ParseInt(ns, 10, 0)
				if err != nil {
					panic(err)
				}
				k, err := strconv.ParseInt(ks, 10, 0)
				if err != nil {
					panic(err)
				}
				buttons = append(buttons, Button{
					buttonType: SetButton,
					n:          int(n),
					k:          int(k),
				})
			}
		}
	}
	return buttons
}

func part2(buttonString string) int {
	buttons := parseButtons(buttonString)
	uniqueNumbers := make(map[int]bool)
	startingNumber := 0
	uniqueNumbers[startingNumber] = true
	uniqueNumbers = recurseButtons(startingNumber, buttons, uniqueNumbers)
	sum := 0

	for n := range uniqueNumbers {
		sum += n
	}

	return sum
}

func recurseButtons(number int, buttons []Button, unique1 map[int]bool) map[int]bool {
	for _, b := range buttons {
		n := applyButtonToNumber(number, b)
		if !unique1[n] && n <= 9999 {
			unique1[n] = true
			unique2 := recurseButtons(n, buttons, unique1)
			for k := range unique2 {
				unique1[k] = true
			}

		}
	}
	return unique1
}

func main() {
	buttonString := input
	fmt.Println("Part 1:", part1(buttonString))
	fmt.Println("Part 2:", part2(buttonString))
}
