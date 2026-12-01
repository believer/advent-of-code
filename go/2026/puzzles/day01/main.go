package main

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/believer/aoc-utils/files"
	"github.com/believer/aoc-utils/utils"
)

func main() {
	fmt.Println("Part 1: ", part1("input.txt"))
	fmt.Println("Part 2: ", part2("input.txt"))
}

func part1(name string) int {
	return calculate(name, false)
}

func part2(name string) int {
	return calculate(name, true)
}

func calculate(name string, isReverse bool) int {
	lines := files.ReadLines(name)

	// IDs are at most three digits, so the ID can be the index
	var counts [1000]int
	var ids []int

	for _, l := range lines {
		id := utils.MustIntFromString(l)

		if counts[id] == 0 {
			ids = append(ids, id)
		}

		counts[id]++
	}

	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})

	// Part 2 - Least common
	if isReverse {
		slices.Reverse(ids)
	}

	return utils.Prod(ids[:3])
}
