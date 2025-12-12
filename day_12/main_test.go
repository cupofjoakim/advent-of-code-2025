package main

import (
	"aoc/lib"
	"testing"
)

func TestPart1(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	contents := lib.ReadFile(input)
	expected := 3
	if got := part1(contents); got != expected {
		t.Errorf("part1 = %d, want %d", got, expected)
	}
}
