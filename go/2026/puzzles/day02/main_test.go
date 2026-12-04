package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	t.Run("Part 1", func(t *testing.T) {
		expected := 16
		actual := part1("test-input.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 1 - 2", func(t *testing.T) {
		expected := 11
		actual := part1("test-input-2.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 1 - 3", func(t *testing.T) {
		expected := 30
		actual := part1("test-input-3.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 1 - 4", func(t *testing.T) {
		expected := 35
		actual := part1("test-input-4.txt")
		assert.Equal(t, expected, actual)
	})
}

func TestPart2(t *testing.T) {
	t.Run("Part 2", func(t *testing.T) {
		expected := 32
		actual := part2("test-input-part-2.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 2 - 2", func(t *testing.T) {
		expected := 33
		actual := part2("test-input-part-2-2.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 2 - 3", func(t *testing.T) {
		expected := 55
		actual := part2("test-input-part-2-3.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Part 2 - 4", func(t *testing.T) {
		expected := 103
		actual := part2("test-input-part-2-4.txt")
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
