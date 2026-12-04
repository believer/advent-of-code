package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/believer/aoc-utils/files"
)

// Took me way too long. When I finally just created the visualization
// from the example of which waypoint the robot is on it became easier
// to understand. Part 2 was quite easy as I saw the pattern instantly.

func main() {
	fmt.Println("Part 1: ", part1("input.txt"))
	fmt.Println("Part 2: ", part2("input.txt"))
}

func part1(name string) (steps int) {
	return walk(files.Read((name)))
}

func part2(name string) int {
	program := files.Read(name)

	// Re-order in backwards order with R as priority 1
	// as that would always yield the longest jump starting from R
	order := map[rune]int{
		'r': 0,
		'v': 1,
		'b': 2,
		'g': 3,
		'y': 4,
		'o': 5,
	}
	r := []rune(program)
	sort.Slice(r, func(i, j int) bool {
		return order[r[i]] < order[r[j]]
	})
	program = string(r)

	return walk(program)
}

func walk(program string) (steps int) {
	waypoints := strings.Repeat("roygbv", len(program))

	for p := range strings.SplitSeq(program, "") {
		if wp := strings.Index(waypoints[steps+1:], p); wp > -1 {
			steps += wp + 1
		}
	}

	return steps
}
