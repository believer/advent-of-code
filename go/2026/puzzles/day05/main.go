package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/believer/aoc-utils/files"
	"github.com/believer/aoc-utils/utils"
)

func main() {
	fmt.Println("Part 1: ", part1("input.txt"))
	fmt.Println("Part 2: ", part2("input.txt"))
}

func part1(name string) int {
	buttons, frontier, seen := prep(name)

	for range 3 {
		frontier = microwave(frontier, buttons, seen)
	}

	return sum(seen)
}

func part2(name string) int {
	buttons, frontier, seen := prep(name)

	for len(frontier) > 0 {
		frontier = microwave(frontier, buttons, seen)
	}

	return sum(seen)
}

func prep(name string) ([]string, []string, map[string]bool) {
	buttons := strings.Fields(files.Read(name))

	seen := map[string]bool{"0": true}
	frontier := []string{"0"}

	return buttons, frontier, seen
}

func microwave(frontier, buttons []string, seen map[string]bool) (next []string) {
	for _, display := range frontier {
		for _, b := range buttons {
			d := press(display, strings.Trim(b, "[]"))

			if !seen[d] {
				seen[d] = true
				next = append(next, d)
			}
		}
	}

	return next
}

func press(display, instruction string) (output string) {
	switch {
	case instruction[:1] == "*":
		a := utils.MustIntFromString(display)
		b := utils.MustIntFromString(instruction[1:])
		output = strconv.Itoa(a * b)

	case instruction[:1] == "/":
		a := utils.MustIntFromString(display)
		b := utils.MustIntFromString(instruction[1:])
		output = strconv.Itoa(a / b)

	case strings.Contains(instruction, "->"):
		change := strings.Split(instruction, "->")
		output = strings.ReplaceAll(display, change[0], change[1])

	case instruction == "oct":
		output = strconv.FormatInt(int64(utils.MustIntFromString(display)), 8)

	case instruction == "bksp":
		output = display[:len(display)-1]

		if output == "" {
			output = "0"
		}

	default:
		if display == "0" {
			output = instruction
		} else {
			output = display + instruction
		}
	}

	if len(output) > 4 {
		return display
	}

	return output
}

func sum(values map[string]bool) (sum int) {
	for d := range values {
		sum += utils.MustIntFromString(d)
	}

	return sum
}
