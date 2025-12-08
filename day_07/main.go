package main

import (
	"aoc/lib"
	"fmt"
)

func getConstructedGrid(runeGrid [][]rune) ([][]rune, int) {
	splitterCount := 0

	for i, line := range runeGrid {
		for j, char := range line {

			if i == 0 {
				continue
			}

			// look at rune above. If `S` or `|`, current should be turned into `|`
			runeAbove := runeGrid[i-1][j]
			if (runeAbove == 'S' || runeAbove == '|') && char == '.' {
				runeGrid[i][j] = '|'
			}

			// if current is `^` and above is `|`, turn `.` on left and right into `|`. Increment for each split created, they could already have been converted
			if char == '^' && runeAbove == '|' {
				anySplit := false
				if j > 0 {
					if runeGrid[i][j-1] == '.' {
						runeGrid[i][j-1] = '|'
						anySplit = true
					}
				}
				if j < len(line)-1 {
					if runeGrid[i][j+1] == '.' {
						runeGrid[i][j+1] = '|'
						anySplit = true
					}
				}
				if anySplit {
					splitterCount++
				}
			}

		}
	}

	return runeGrid, splitterCount
}

func part1(rawRuneGrid [][]rune) int {
	runeGrid, splitterCount := getConstructedGrid(rawRuneGrid)

	// log final grid
	fmt.Println("Final grid:")
	for _, line := range runeGrid {
		fmt.Println(string(line))
	}

	return splitterCount
}

func part2(rawRuneGrid [][]rune) int {
	runeGrid, _ := getConstructedGrid(rawRuneGrid)

	rows := len(runeGrid)
	cols := len(runeGrid[0])

	// Initialize path counts
	counts := make([][]int, rows)
	for i := range counts {
		counts[i] = make([]int, cols)
	}

	// Bottom row: each | starts with 1 path
	for j := 0; j < cols; j++ {
		if runeGrid[rows-1][j] == '|' {
			counts[rows-1][j] = 1
		}
	}

	// Work upward
	for i := rows - 2; i >= 0; i-- {
		for j := 0; j < cols; j++ {
			char := runeGrid[i][j]
			if char == '|' || char == 'S' {
				// Count comes from directly below
				counts[i][j] = counts[i+1][j]
			} else if char == '^' {
				// Sum paths from left-below and right-below
				left, right := 0, 0
				if j > 0 {
					left = counts[i+1][j-1]
				}
				if j < cols-1 {
					right = counts[i+1][j+1]
				}
				counts[i][j] = left + right
			}
		}
	}

	// Find S and return its count
	for j := 0; j < cols; j++ {
		if runeGrid[0][j] == 'S' {
			return counts[0][j]
		}
	}

	return 0
}

func main() {
	input := lib.GetInputPath(lib.InputFile(), 1)
	runes := lib.ReadRunes(input)
	fmt.Println("Part 1:", part1(runes))
	fmt.Println("Part 2:", part2(runes))
}
