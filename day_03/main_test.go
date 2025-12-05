package main

import (
	"aoc/lib"
	"testing"
)

func TestPart1(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	banks := lib.ReadDigits(input)

	expected := 357
	if got := part1(banks); got != expected {
		t.Errorf("part1 = %d, want %d", got, expected)
	}
}

func TestPart2(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	banks := lib.ReadDigits(input)

	expected := 3121910778619
	if got := part2(banks); got != expected {
		t.Errorf("part2 = %d, want %d", got, expected)
	}
}
