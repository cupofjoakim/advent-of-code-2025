package main

import (
	"aoc/lib"
	"testing"
)

func TestPart1(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	lines := lib.ReadLines(input)
	instructions := parseInput(lines)

	expected := 3
	if got := part1(instructions); got != expected {
		t.Errorf("part1 = %d, want %d", got, expected)
	}
}

func TestPart2(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	lines := lib.ReadLines(input)
	instructions := parseInput(lines)

	expected := 6
	if got := part2(instructions); got != expected {
		t.Errorf("part2 = %d, want %d", got, expected)
	}
}
