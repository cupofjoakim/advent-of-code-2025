package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

func getInputPath(filename string) string {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		log.Fatal("Could not get current file path")
	}
	return filepath.Join(filepath.Dir(currentFile), filename)
}

func readAndParseInput(path string) [][]rune {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var lines [][]rune

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		lines = append(lines, []rune(scanner.Text()))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return lines
}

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

func part1(lines [][]rune) {
	removable := getRemovable(lines)

	fmt.Println("Part 1 - Count of '@' with fewer than 4 adjacent '@':", len(removable))
	fmt.Println("Test Expected: ", 13)
}

func part2(lines [][]rune) {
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

	fmt.Println("Part 2 - Count of '@' with fewer than 4 adjacent '@':", len(allRemoved))
	fmt.Println("Test Expected: ", 43)
}

func main() {
	inputFile := "test-input.txt"
	if len(os.Args) > 1 && os.Args[1] == "real" {
		inputFile = "input.txt"
	}

	lines := readAndParseInput(getInputPath(inputFile))
	part1(lines)
	part2(lines)
}
