package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func getInputPath(filename string) string {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		log.Fatal("Could not get current file path")
	}
	return filepath.Join(filepath.Dir(currentFile), filename)
}

type IdRange struct {
	start int
	end   int
}

func new_range(line string) IdRange {
	var start, end int
	fmt.Sscanf(line, "%d-%d", &start, &end)
	return IdRange{start: start, end: end}
}

func read_and_parse_input(path string) []IdRange {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var instructions []IdRange

	fileScanner := bufio.NewScanner(file)
	fileScanner.Split(bufio.ScanLines)

	for fileScanner.Scan() {
		var raw_ranges = strings.Split(fileScanner.Text(), ",")
		for _, raw_range := range raw_ranges {
			instructions = append(instructions, new_range(raw_range))
		}
	}

	file.Close()

	return instructions
}

func split_in_half(s string) (string, string, error) {
	N := len(s)

	// 1. Check Length
	if N%2 != 0 {
		// Uneven length, return empty strings as requested.
		return "", "", errors.New("cannot split string: length is uneven")
	}

	// 2. Find Midpoint
	mid := N / 2

	// 3. Slice the string
	// First half: starts at index 0, ends at index mid-1
	firstHalf := s[0:mid]

	// Second half: starts at index mid, ends at the end of the string
	secondHalf := s[mid:]

	return firstHalf, secondHalf, nil
}

func is_only_repeating_patterns(s string) bool {
	N := len(s)
	if N < 2 {
		// A string must have a length of at least 2 to contain a repeating pattern P^k (k >= 2).
		return false
	}

	// Iterate all possible pattern lengths (L) from 1 up to N/2
	for L := 1; L <= N/2; L++ {

		// 1. Check Divisibility
		// If the total length N is not divisible by L, this length is impossible.
		if N%L != 0 {
			continue
		}

		// 2. Define the Pattern (P)
		// The assumed pattern is the first L characters.
		pattern := s[0:L]

		// Flag to track if the current pattern L works
		isRepeating := true

		// 3. Check for Repetition
		// Start checking from the second block (index L)
		for i := L; i < N; i += L {

			// Extract the current block/chunk
			currentChunk := s[i : i+L]

			// Compare the chunk with the initial pattern
			if currentChunk != pattern {
				isRepeating = false
				break // Mismatch found, break the inner loop
			}
		}

		// 4. Success
		// If the inner loop finished without a mismatch, we found a repeating pattern.
		if isRepeating {
			return true
		}
	}

	// 5. Failure
	// Checked all possible pattern lengths, no match found.
	return false
}

func find_repeating_in_range_1(current_range IdRange) []int {
	var repeating []int
	for i := current_range.start; i <= current_range.end; i++ {
		as_string := fmt.Sprintf("%d", i)

		firstHalf, secondHalf, err := split_in_half(as_string)
		if err != nil {
			continue
		}
		if firstHalf == secondHalf {
			repeating = append(repeating, i)
		}
	}
	fmt.Printf("Found %d repeating entries for range %d-%d: %v\n", len(repeating), current_range.start, current_range.end, repeating)
	return repeating
}

func find_repeating_in_range_2(current_range IdRange) []int {
	var repeating []int
	for i := current_range.start; i <= current_range.end; i++ {
		as_string := fmt.Sprintf("%d", i)

		if is_only_repeating_patterns(as_string) {
			repeating = append(repeating, i)
		}
	}
	fmt.Printf("Found %d repeating entries for range %d-%d: %v\n", len(repeating), current_range.start, current_range.end, repeating)
	return repeating
}

func part1(instructions []IdRange) {
	var invalid_ids []int
	for _, current_range := range instructions {
		invalid_ids = append(invalid_ids, find_repeating_in_range_1(current_range)...)
	}
	fmt.Println("Invalid IDs with repeating substrings:", invalid_ids)

	// sum up invalid IDs
	sum := 0
	for _, id := range invalid_ids {
		sum += id
	}
	fmt.Println("__PART_1__ Sum of invalid IDs:", sum)
}

func part2(instructions []IdRange) {
	var invalid_ids []int
	for _, current_range := range instructions {
		invalid_ids = append(invalid_ids, find_repeating_in_range_2(current_range)...)
	}
	fmt.Println("Invalid IDs with repeating substrings:", invalid_ids)

	// sum up invalid IDs
	sum := 0
	for _, id := range invalid_ids {
		sum += id
	}
	fmt.Println("__PART_2__ Sum of invalid IDs:", sum)
}

func main() {
	inputFile := "test-input.txt"
	if len(os.Args) > 1 && os.Args[1] == "real" {
		inputFile = "input.txt"
	}

	instructions := read_and_parse_input(getInputPath(inputFile))

	part1(instructions)
	part2(instructions)
}
