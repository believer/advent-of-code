package main

import (
	"fmt"
	"strings"

	"github.com/believer/aoc-utils/files"
	"github.com/believer/aoc-utils/utils"
)

// Improved by Opus 5.5

// The screen shows at most four digits, so every display is in 0..maxDisplay
const maxDisplay = 9999

type op int

const (
	opDigit op = iota
	opMultiply
	opDivide
	opReplace
	opOctal
	opBackspace
)

type button struct {
	op       op
	arg      int
	shift    int // 10^len(digits) for digit buttons
	from, to int // digits for replace buttons
}

func main() {
	fmt.Println("Part 1: ", part1("input.txt"))
	fmt.Println("Part 2: ", part2("input.txt"))
}

func part1(name string) int {
	return search(name, 3)
}

func part2(name string) int {
	return search(name, -1)
}

// Sum every distinct display reachable in at most maxRounds presses,
// or any number of presses when maxRounds is negative.
func search(name string, maxRounds int) int {
	buttons := parseButtons(files.Read(name))

	var seen [maxDisplay + 1]bool
	seen[0] = true
	sum := 0

	// Each round presses every button on the displays the previous round
	// found, queue[start:end], and appends the new ones after them.
	queue := []int{0}

	for start, round := 0, 0; start < len(queue) && round != maxRounds; round++ {
		end := len(queue)

		for _, display := range queue[start:end] {
			for _, b := range buttons {
				d := press(display, b)

				if !seen[d] {
					seen[d] = true
					sum += d
					queue = append(queue, d)
				}
			}
		}

		start = end
	}

	return sum
}

func parseButtons(input string) []button {
	buttons := []button{}

	for b := range strings.FieldsSeq(input) {
		instruction := strings.Trim(b, "[]")

		switch {
		case instruction[0] == '*':
			buttons = append(buttons, button{op: opMultiply, arg: utils.MustIntFromString(instruction[1:])})

		case instruction[0] == '/':
			buttons = append(buttons, button{op: opDivide, arg: utils.MustIntFromString(instruction[1:])})

		case strings.Contains(instruction, "->"):
			from, to, _ := strings.Cut(instruction, "->")
			buttons = append(buttons, button{op: opReplace, from: utils.MustIntFromString(from), to: utils.MustIntFromString(to)})

		case instruction == "oct":
			buttons = append(buttons, button{op: opOctal})

		case instruction == "bksp":
			buttons = append(buttons, button{op: opBackspace})

		default:
			shift := 1
			for range instruction {
				shift *= 10
			}

			buttons = append(buttons, button{op: opDigit, arg: utils.MustIntFromString(instruction), shift: shift})
		}
	}

	return buttons
}

// Press b with display showing. A result above four digits does nothing.
func press(display int, b button) int {
	output := display

	switch b.op {
	case opDigit:
		output = display*b.shift + b.arg

	case opMultiply:
		output = display * b.arg

	case opDivide:
		output = display / b.arg

	case opReplace:
		output = 0

		// Walk the digits from the right. Zero still has one digit.
		for rest, place := display, 1; place == 1 || rest > 0; place *= 10 {
			digit := rest % 10
			if digit == b.from {
				digit = b.to
			}

			output += digit * place
			rest /= 10
		}

	case opOctal:
		output = 0

		// Octal digits, written as a decimal number
		for rest, place := display, 1; rest > 0; place *= 10 {
			output += rest % 8 * place
			rest /= 8
		}

	case opBackspace:
		output = display / 10
	}

	if output > maxDisplay {
		return display
	}

	return output
}
