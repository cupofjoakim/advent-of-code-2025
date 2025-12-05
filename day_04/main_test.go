package main

import (
	"aoc/lib"
	"testing"
)

func TestPart1(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	lines := lib.ReadRunes(input)

	expected := 13
	if got := part1(lines); got != expected {
		t.Errorf("part1 = %d, want %d", got, expected)
	}
}

func TestPart2(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	lines := lib.ReadRunes(input)

	expected := 43
	if got := part2(lines); got != expected {
		t.Errorf("part2 = %d, want %d", got, expected)
	}
}
