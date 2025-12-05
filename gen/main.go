package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const mainTemplate = `package main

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

func readAndParseInput(path string) []string {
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

func part1(lines []string) {
	fmt.Println("__PART_1__", "TODO")
}

func part2(lines []string) {
	fmt.Println("__PART_2__", "TODO")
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
`

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run gen/main.go <day_number>")
		fmt.Println("Example: go run gen/main.go 6")
		os.Exit(1)
	}

	dayNum, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Printf("Invalid day number: %s\n", os.Args[1])
		os.Exit(1)
	}

	dayDir := fmt.Sprintf("day_%02d", dayNum)

	// Check if directory already exists
	if _, err := os.Stat(dayDir); err == nil {
		fmt.Printf("Directory %s already exists\n", dayDir)
		os.Exit(1)
	}

	// Create directory
	if err := os.MkdirAll(dayDir, 0755); err != nil {
		fmt.Printf("Failed to create directory: %v\n", err)
		os.Exit(1)
	}

	// Create go.mod
	goModContent := fmt.Sprintf("module aoc/day_%02d\n\ngo 1.23.2\n", dayNum)
	if err := os.WriteFile(filepath.Join(dayDir, "go.mod"), []byte(goModContent), 0644); err != nil {
		fmt.Printf("Failed to create go.mod: %v\n", err)
		os.Exit(1)
	}

	// Create main.go
	if err := os.WriteFile(filepath.Join(dayDir, "main.go"), []byte(mainTemplate), 0644); err != nil {
		fmt.Printf("Failed to create main.go: %v\n", err)
		os.Exit(1)
	}

	// Create empty input files
	if err := os.WriteFile(filepath.Join(dayDir, "input.txt"), []byte(""), 0644); err != nil {
		fmt.Printf("Failed to create input.txt: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(filepath.Join(dayDir, "test-input.txt"), []byte(""), 0644); err != nil {
		fmt.Printf("Failed to create test-input.txt: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Created %s with:\n", dayDir)
	fmt.Println("  - go.mod")
	fmt.Println("  - main.go")
	fmt.Println("  - input.txt")
	fmt.Println("  - test-input.txt")
	fmt.Printf("\nRun with: cd %s && go run .\n", dayDir)
}
