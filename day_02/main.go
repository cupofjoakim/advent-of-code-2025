package main

import (
	"aoc/lib"
	"errors"
	"fmt"
	"strings"
)

type IdRange struct {
	start int
	end   int
}

func new_range(line string) IdRange {
	var start, end int
	fmt.Sscanf(line, "%d-%d", &start, &end)
	return IdRange{start: start, end: end}
}

func parseInput(lines []string) []IdRange {
	var ranges []IdRange
	for _, line := range lines {
		var raw_ranges = strings.Split(line, ",")
		for _, raw_range := range raw_ranges {
			ranges = append(ranges, new_range(raw_range))
		}
	}
	return ranges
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
	return repeating
}

func part1(ranges []IdRange) int {
	var invalid_ids []int
	for _, current_range := range ranges {
		invalid_ids = append(invalid_ids, find_repeating_in_range_1(current_range)...)
	}

	sum := 0
	for _, id := range invalid_ids {
		sum += id
	}
	return sum
}

func part2(ranges []IdRange) int {
	var invalid_ids []int
	for _, current_range := range ranges {
		invalid_ids = append(invalid_ids, find_repeating_in_range_2(current_range)...)
	}

	sum := 0
	for _, id := range invalid_ids {
		sum += id
	}
	return sum
}

func main() {
	input := lib.GetInputPath(lib.InputFile(), 1)
	lines := lib.ReadLines(input)
	ranges := parseInput(lines)

	fmt.Println("Part 1:", part1(ranges))
	fmt.Println("Part 2:", part2(ranges))
}
