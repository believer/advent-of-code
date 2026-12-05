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
	buttons := strings.Fields(files.Read(name))

	seen := map[string]bool{"0": true}
	frontier := []string{"0"}

	for range 3 {
		next := []string{}

		for _, display := range frontier {
			for _, b := range buttons {
				d := press(display, strings.Trim(b, "[]"))

				if !seen[d] {
					seen[d] = true
					next = append(next, d)
				}
			}
		}

		frontier = next
	}

	sum := 0
	for d := range seen {
		sum += utils.MustIntFromString(d)
	}

	return sum
}

func part2(name string) int {
	buttons := strings.Fields(files.Read(name))

	seen := map[string]bool{"0": true}
	frontier := []string{"0"}

	for len(frontier) > 0 {
		next := []string{}

		for _, display := range frontier {
			for _, b := range buttons {
				d := press(display, strings.Trim(b, "[]"))

				if !seen[d] {
					seen[d] = true
					next = append(next, d)
				}
			}
		}

		frontier = next
	}

	sum := 0
	for d := range seen {
		sum += utils.MustIntFromString(d)
	}

	return sum
}

func press(display, instruction string) (output string) {
	switch {
	case instruction[:1] == "*":
		output = strconv.Itoa(utils.MustIntFromString(display) * utils.MustIntFromString(instruction[1:]))

	case instruction[:1] == "/":
		output = strconv.Itoa(utils.MustIntFromString(display) / utils.MustIntFromString(instruction[1:]))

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
