package main

import (
	"cmp"
	"fmt"
	"maps"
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
	values := make(map[string]int)

	for _, l := range lines {
		if _, ok := values[l]; ok {
			values[l]++
		} else {
			values[l] = 1
		}
	}

	ids := slices.Collect(maps.Keys(values))
	slices.SortFunc(ids, func(a, b string) int {
		return cmp.Or(cmp.Compare(values[b], values[a]), cmp.Compare(a, b))
	})

	if isReverse {
		slices.Reverse(ids)
	}

	total := 1
	for _, id := range ids[:3] {
		total *= utils.MustIntFromString(id)
	}

	return total
}
