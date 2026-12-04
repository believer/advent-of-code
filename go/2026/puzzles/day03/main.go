package main

import (
	"fmt"

	"github.com/believer/aoc-utils/files"
	"github.com/believer/aoc-utils/grid"
)

func main() {
	fmt.Println("Part 1: ", part1("input.txt"))
	fmt.Println("Part 2: ", part2("input.txt"))
}

func part1(name string) (count int) {
	forest, trees := mapForest(name)

	for i, p := range trees {
		for _, q := range trees[i+1:] {
			// Stop if q is no longer on the same row as p
			if q.Y != p.Y {
				break
			}

			v := q.Sub(p)
			down := v.TurnRight()

			// v is our top side. Match that against two vectors
			// turned down. If all produce a tree, we've got a match.
			// # --- v ---> #
			// |            |
			// down       down
			// |            |
			// v            v
			// #            #   <- Both must be trees

			if isTree(forest, p.Add(down)) && isTree(forest, q.Add(down)) {
				count++
			}
		}
	}

	return count
}

func part2(name string) (count int) {
	forest, trees := mapForest(name)

	for i, p := range trees {
		for _, q := range trees[i+1:] {
			v := q.Sub(p)

			// Similar to part 1 but check both directions
			for _, side := range []grid.Point{v.TurnRight(), v.TurnLeft()} {
				if isTree(forest, p.Add(side)) && isTree(forest, q.Add(side)) {
					count++
				}
			}
		}
	}

	return count / 4
}

func mapForest(name string) (grid.Grid, []grid.Point) {
	lines := files.ReadLines(name)
	forest := grid.New(lines)
	trees := forest.FindAll('#')

	return forest, trees
}

func isTree(g grid.Grid, p grid.Point) bool {
	b, ok := g.TryGet(p)
	return ok && b == '#'
}
