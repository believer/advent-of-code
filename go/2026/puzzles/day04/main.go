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
	// Reused for every instruction count, only the first
	// instructionCount slots are used
	instructions := make([]byte, len(barcode))

	for instructionCount := 1; instructionCount <= len(barcode); instructionCount++ {
		if canPrint(barcode, instructions[:instructionCount]) {
			return instructionCount
		}
	}

	return len(barcode)
}

func canPrint(barcode string, instructions []byte) bool {
	// All unknown
	for slot := range instructions {
		instructions[slot] = unknown
	}

	for position := range len(barcode) {
		color := barcode[position]

		if color == unknown {
			continue
		}

		slot := position % len(instructions)

		switch instructions[slot] {
		case unknown:
			instructions[slot] = color
		case color:
			// Same color already chosen, nothing to do
		default:
			return false
		}
	}

	return true
}
