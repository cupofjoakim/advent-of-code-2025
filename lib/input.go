package lib

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

// GetInputPath returns the absolute path to a file relative to the caller's source file.
// Use skip=1 when calling directly from main, skip=2 if wrapped in another function.
func GetInputPath(filename string, skip int) string {
	_, currentFile, _, ok := runtime.Caller(skip)
	if !ok {
		log.Fatal("Could not get current file path")
	}
	return filepath.Join(filepath.Dir(currentFile), filename)
}

// InputFile returns "test-input.txt" by default, or "input.txt" if "real" is passed as first arg.
func InputFile() string {
	if len(os.Args) > 1 && os.Args[1] == "real" {
		return "input.txt"
	}
	return "test-input.txt"
}

// ReadFile reads a file and returns its content as a string.
func ReadFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	return string(data)
}

// ReadLines reads a file and returns all lines as a string slice.
func ReadLines(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return lines
}

// ReadRunes reads a file and returns each line as a []rune (useful for grid puzzles).
func ReadRunes(path string) [][]rune {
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

// ReadDigits reads a file and returns each line as a slice of single digits (0-9).
func ReadDigits(path string) [][]int {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var result [][]int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var row []int
		for _, char := range scanner.Text() {
			row = append(row, int(char-'0'))
		}
		result = append(result, row)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return result
}

func ReadCoords(path string) []Coordinate {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var coords []Coordinate
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var x, y int
		fmt.Sscanf(scanner.Text(), "%d,%d", &x, &y)
		coords = append(coords, Coordinate{X: x, Y: y})
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return coords
}
