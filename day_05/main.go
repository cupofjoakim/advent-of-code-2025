package main

import (
	"aoc/lib"
	"fmt"
	"sort"
)

func parseInput(lines []string) ([]lib.Range, []int) {
	var ranges []lib.Range
	var ids []int
	hasEncounteredEmptyLine := false

	for _, line := range lines {
		if line == "" {
			hasEncounteredEmptyLine = true
			continue
		}

		if !hasEncounteredEmptyLine {
			ranges = append(ranges, lib.ParseRange(line))
		} else {
			var id int
			fmt.Sscanf(line, "%d", &id)
			ids = append(ids, id)
		}
	}

	return ranges, ids
}

func part1(ranges []lib.Range, ids []int) int {
	count := 0
	for _, id := range ids {
		for _, r := range ranges {
			if r.Contains(id) {
				count++
				break
			}
		}
	}
	return count
}

func part2(ranges []lib.Range) int {
	// Sort ranges by start value
	sorted := make([]lib.Range, len(ranges))
	copy(sorted, ranges)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Start < sorted[j].Start
	})

	// Merge overlapping ranges
	var merged []lib.Range
	for _, r := range sorted {
		if len(merged) == 0 || r.Start > merged[len(merged)-1].End+1 {
			// No overlap, add new range
			merged = append(merged, r)
		} else {
			// Overlapping or adjacent, extend the last range
			if r.End > merged[len(merged)-1].End {
				merged[len(merged)-1].End = r.End
			}
		}
	}

	// Sum up distinct IDs from merged ranges
	count := 0
	for _, r := range merged {
		count += r.Length()
	}
	return count
}

func main() {
	input := lib.GetInputPath(lib.InputFile(), 1)
	lines := lib.ReadLines(input)
	ranges, ids := parseInput(lines)
	fmt.Println("Part 1:", part1(ranges, ids))
	fmt.Println("Part 2:", part2(ranges))
}
