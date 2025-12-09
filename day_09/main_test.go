package main

import (
	"aoc/lib"
	"testing"
)

func TestPart1(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	coords := lib.ReadCoords(input)
	expected := 50
	if got := part1(coords); got != expected {
		t.Errorf("part1 = %d, want %d", got, expected)
	}
}

func TestPart2(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	coords := lib.ReadCoords(input)
	expected := 24
	if got := part2(coords); got != expected {
		t.Errorf("part2 = %d, want %d", got, expected)
	}
}
