package main

import (
	"aoc/lib"
	"testing"
)

func TestPart1(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	lines := lib.ReadLines(input)
	ranges := parseInput(lines)

	expected := 1227775554
	if got := part1(ranges); got != expected {
		t.Errorf("part1 = %d, want %d", got, expected)
	}
}

func TestPart2(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	lines := lib.ReadLines(input)
	ranges := parseInput(lines)

	expected := 4174379265
	if got := part2(ranges); got != expected {
		t.Errorf("part2 = %d, want %d", got, expected)
	}
}
