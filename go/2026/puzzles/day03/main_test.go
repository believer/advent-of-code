package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	t.Run("Part 1", func(t *testing.T) {
		expected := 1
		actual := part1("test-input.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Evenly spaced", func(t *testing.T) {
		expected := 5
		actual := part1("test-input-mix.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("All trees", func(t *testing.T) {
		expected := 30
		actual := part1("test-input-full.txt")
		assert.Equal(t, expected, actual)
	})
}

func TestPart2(t *testing.T) {
	t.Run("Part 2", func(t *testing.T) {
		expected := 1
		actual := part2("test-input.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 2", func(t *testing.T) {
		expected := 6
		actual := part2("test-input-part-2.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("All trees", func(t *testing.T) {
		expected := 196
		actual := part2("test-input-part-2-full.txt")
		assert.Equal(t, expected, actual)
	})
}

func BenchmarkPart1(b *testing.B) {
	for b.Loop() {
		part1("input.txt")
	}
}

func BenchmarkPart2(b *testing.B) {
	for b.Loop() {
		part2("input.txt")
	}
}
