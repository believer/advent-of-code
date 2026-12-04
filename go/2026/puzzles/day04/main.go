package main

import (
	"fmt"
	"strings"

	"github.com/believer/aoc-utils/files"
)

func main() {
	fmt.Println("Part 1: ", part1("input.txt"))
	fmt.Println("Part 2: ", part2("input.txt"))
}

func part1(name string) (total int) {
	barcodes := files.ReadLines(name)

	for _, barcode := range barcodes {
		total += fewestInstructions(barcode)
	}

	return total
}

// The newlines were a mistake, every line is part of one long barcode
func part2(name string) int {
	barcode := strings.Join(files.ReadLines(name), "")

	return fewestInstructions(barcode)
}

const unknown = '?'

// The printer repeats the instructions, so the barcode position
// becomes instruction number position % instructionCount. An
// instruction count works if every known color that lands on the
// same instruction agrees. Using every color as an instruction always
// works, so the loop always returns.
//
// o??v???y with 5 instructions:
//
// position:    0 1 2 3 4 5 6 7
// barcode:     o ? ? v ? ? ? y
// instruction: 0 1 2 3 4 0 1 2
//
// Instruction 0 gets o and ?, instruction 2 gets ? and y. No conflicts.
func fewestInstructions(barcode string) int {
	for instructionCount := 1; instructionCount <= len(barcode); instructionCount++ {
		if canPrint(barcode, instructionCount) {
			return instructionCount
		}
	}

	return len(barcode)
}

func canPrint(barcode string, instructionCount int) bool {
	for instruction := range instructionCount {
		if !colorsAgree(barcode, instruction, instructionCount) {
			return false
		}
	}

	return true
}

// Check one instruction at a time by stepping over the positions it
// prints. A wrong instruction count usually fails within the first few
// positions of instruction 0, instead of after a full round of
// instructions when checking position by position.
func colorsAgree(barcode string, instruction, instructionCount int) bool {
	var chosen byte = unknown

	for position := instruction; position < len(barcode); position += instructionCount {
		color := barcode[position]

		switch {
		case color == unknown, color == chosen:
			// Nothing new to check
		case chosen == unknown:
			chosen = color
		default:
			return false
		}
	}

	return true
}
