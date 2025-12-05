package main

import (
	"aoc/lib"
	"fmt"
)

func matchesAt(lines [][]rune, i, j int, target rune) bool {
	if i < 0 || i >= len(lines) {
		return false
	}
	if j < 0 || j >= len(lines[i]) {
		return false
	}
	return lines[i][j] == target
}

var relativeDirections = [][2]int{
	{-1, -1}, {-1, 0}, {-1, 1},
	{0, -1}, {0, 1},
	{1, -1}, {1, 0}, {1, 1},
}

func getRemovable(lines [][]rune) [][2]int {
	var removable [][2]int

	for i, line := range lines {
		for j, char := range line {
			if char != '@' {
				continue
			}

			matches := 0
			// check all 8 directions
			for _, dir := range relativeDirections {
				if matchesAt(lines, i+dir[0], j+dir[1], '@') {
					matches++
				}
			}

			if matches < 4 {
				removable = append(removable, [2]int{i, j})
			}
		}
	}

	return removable
}

func part1(lines [][]rune) int {
	removable := getRemovable(lines)
	return len(removable)
}

func part2(lines [][]rune) int {
	var allRemoved [][2]int
	newRemovable := getRemovable(lines)

	for len(newRemovable) > 0 {
		allRemoved = append(allRemoved, newRemovable...)

		// remove the found indexes from lines
		for _, idx := range newRemovable {
			lines[idx[0]][idx[1]] = '.'
		}

		newRemovable = getRemovable(lines)
	}

	return len(allRemoved)
}

func main() {
	input := lib.GetInputPath(lib.InputFile(), 1)
	lines := lib.ReadRunes(input)
	fmt.Println("Part 1:", part1(lines))

	// Re-read for part2 since part1 could mutate (though currently doesn't)
	lines = lib.ReadRunes(input)
	fmt.Println("Part 2:", part2(lines))
}
