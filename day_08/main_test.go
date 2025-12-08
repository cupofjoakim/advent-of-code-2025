package main

import (
	"aoc/lib"
	"testing"
)

func TestPart1(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	lines := lib.ReadLines(input)
	nodes := parseNodes(lines)
	expected := 40
	if got := part1(nodes); got != expected {
		t.Errorf("part1 = %d, want %d", got, expected)
	}
}

func TestPart2(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	lines := lib.ReadLines(input)
	nodes := parseNodes(lines)
	expected := 25272
	if got := part2(nodes); got != expected {
		t.Errorf("part2 = %d, want %d", got, expected)
	}
}
