package main

import (
	"fmt"

	"github.com/believer/aoc-utils/files"
	"github.com/believer/aoc-utils/grid"
)

// Improved by Opus 5.5

func main() {
	fmt.Println("Part 1: ", part1("input.txt"))
	fmt.Println("Part 2: ", part2("input.txt"))
}

func part1(name string) int {
	return countSquares(name, false)
}

func part2(name string) int {
	return countSquares(name, true)
}

// Count each square once, from its first corner in row-major order (p)
// along the side that goes right (v). Turning v right gives the side
// going down, and both p+down and q+down must be trees.
//
// Aligned:                   Tilted:
//
// p --- v ---> q                   p
// |            |                 ↙   ↘ v
// down       down              #       q
// |            |                 ↘   ↙ down
// v            v                   #
// #            #
func countSquares(name string, tilted bool) (count int) {
	lines := files.ReadLines(name)
	forest := grid.New(lines)
	trees := forest.FindAll('#')

	isTree := func(g grid.Grid, p grid.Point) bool {
		b, ok := g.TryGet(p)
		return ok && b == '#'
	}

	for i, p := range trees {
		// How many rows below p that q can be. Aligned squares have a
		// flat top side. For tilted ones p+down lands at x = p.X - v.Y,
		// which is off the grid once v.Y > p.X.
		maxRows := 0
		if tilted {
			maxRows = p.X
		}

		for _, q := range trees[i+1:] {
			v := q.Sub(p)

			// Trees are row-major, so v.Y only grows from here
			if v.Y > maxRows {
				break
			}

			// The other side from p goes left or straight down
			if v.X <= 0 {
				continue
			}

			down := v.TurnRight()

			if isTree(forest, p.Add(down)) && isTree(forest, q.Add(down)) {
				count++
			}
		}
	}

	return count
}
