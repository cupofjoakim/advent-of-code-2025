package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const mainTemplate = `package main

import (
	"aoc/lib"
	"fmt"
)

func part1(lines []string) int {
	return 0 // TODO
}

func part2(lines []string) int {
	return 0 // TODO
}

func main() {
	input := lib.GetInputPath(lib.InputFile(), 1)
	lines := lib.ReadLines(input)
	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}
`

const testTemplate = `package main

import (
	"aoc/lib"
	"testing"
)

func TestPart1(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	lines := lib.ReadLines(input)
	expected := 0 // TODO: set expected value
	if got := part1(lines); got != expected {
		t.Errorf("part1 = %d, want %d", got, expected)
	}
}

func TestPart2(t *testing.T) {
	input := lib.GetInputPath("test-input.txt", 1)
	lines := lib.ReadLines(input)
	expected := 0 // TODO: set expected value
	if got := part2(lines); got != expected {
		t.Errorf("part2 = %d, want %d", got, expected)
	}
}
`

func addToGoWork(dayDir string) error {
	content, err := os.ReadFile("go.work")
	if err != nil {
		return err
	}

	// Check if already present
	if strings.Contains(string(content), "./"+dayDir) {
		return nil
	}

	// Insert before the closing paren
	newContent := strings.Replace(
		string(content),
		")",
		"\t./"+dayDir+"\n)",
		1,
	)

	return os.WriteFile("go.work", []byte(newContent), 0644)
}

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

	// Create main_test.go
	if err := os.WriteFile(filepath.Join(dayDir, "main_test.go"), []byte(testTemplate), 0644); err != nil {
		fmt.Printf("Failed to create main_test.go: %v\n", err)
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

	// Add to go.work
	if err := addToGoWork(dayDir); err != nil {
		fmt.Printf("Warning: could not update go.work: %v\n", err)
	}

	fmt.Printf("Created %s with:\n", dayDir)
	fmt.Println("  - go.mod")
	fmt.Println("  - main.go")
	fmt.Println("  - main_test.go")
	fmt.Println("  - input.txt")
	fmt.Println("  - test-input.txt")
	fmt.Println("  - Added to go.work")
	fmt.Printf("\nRun with: go run %s/main.go [real]\n", dayDir)
	fmt.Printf("Test with: go test %s\n", dayDir)
}
