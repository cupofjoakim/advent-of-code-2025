package main

import (
	"aoc/lib"
	"testing"
)

func TestPart1(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	lines := lib.ReadLines(input)
	ranges, ids := parseInput(lines)

	expected := 3
	if got := part1(ranges, ids); got != expected {
		t.Errorf("part1 = %d, want %d", got, expected)
	}
}

func TestPart2(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	lines := lib.ReadLines(input)
	ranges, _ := parseInput(lines)

	expected := 14
	if got := part2(ranges); got != expected {
		t.Errorf("part2 = %d, want %d", got, expected)
	}
}
