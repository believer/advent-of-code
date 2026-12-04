package main

import (
	"fmt"

	"github.com/believer/aoc-utils/files"
)

// Took me way too long. When I finally just created the visualization
// from the example of which waypoint the robot is on it became easier
// to understand. Part 2 was quite easy as I saw the pattern instantly.
// Solved by me, performance improved by Opus 5.5.

// Waypoints repeat "roygbv", so a colour's index is its position mod 6
var idx = [256]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

func main() {
	fmt.Println("Part 1: ", part1("input.txt"))
	fmt.Println("Part 2: ", part2("input.txt"))
}

func part1(name string) (pos int) {
	program := files.Read(name)

	for i := range len(program) {
		pos += step(pos, program[i])
	}

	return pos
}

func part2(name string) (pos int) {
	program := files.Read(name)

	var counts [256]int
	for i := range len(program) {
		counts[program[i]]++
	}

	// Walk in backwards order with R as priority 1 as that would
	// always yield the longest jump starting from R. Each repeat
	// of the same colour is a full lap of 6.
	for _, c := range []byte("rvbgyo") {
		if n := counts[c]; n > 0 {
			pos += step(pos, c) + (n-1)*6
		}
	}

	return pos
}

// step is the distance (1-6) to the next waypoint of colour c.
// The robot always moves, so landing on the same colour is a full lap.
func step(pos int, c byte) int {
	cur := pos % 6
	return (idx[c]-cur+5)%6 + 1
}
