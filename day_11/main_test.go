package main

import (
	"aoc/lib"
	"testing"
)

func TestPart1(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	lines := lib.ReadLines(input)
	expected := 5
	if got := part1(lines); got != expected {
		t.Errorf("part1 = %d, want %d", got, expected)
	}
}

func TestPart2(t *testing.T) {
	input := lib.GetInputPath("test-input2.txt", 1)
	lines := lib.ReadLines(input)
	expected := 2
	if got := part2(lines); got != expected {
		t.Errorf("part2 = %d, want %d", got, expected)
	}
}
