package main

import (
	"aoc/lib"
	"fmt"
	"sort"
)

type FreshRange struct {
	start int
	end   int
}

func parseInput(lines []string) ([]FreshRange, []int) {
	var freshRanges []FreshRange
	var ids []int
	hasEncounteredEmptyLine := false

	for _, line := range lines {
		if line == "" {
			hasEncounteredEmptyLine = true
			continue
		}

		if !hasEncounteredEmptyLine {
			var start, end int
			fmt.Sscanf(line, "%d-%d", &start, &end)
			freshRanges = append(freshRanges, FreshRange{start: start, end: end})
		} else {
			var id int
			fmt.Sscanf(line, "%d", &id)
			ids = append(ids, id)
		}
	}

	return freshRanges, ids
}

func part1(freshRanges []FreshRange, ids []int) int {
	var freshIds []int

	for _, id := range ids {
		for _, fr := range freshRanges {
			if id >= fr.start && id <= fr.end {
				freshIds = append(freshIds, id)
				break
			}
		}
	}
	return len(freshIds)
}

func part2(freshRanges []FreshRange) int {
	// Sort ranges by start value
	sorted := make([]FreshRange, len(freshRanges))
	copy(sorted, freshRanges)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].start < sorted[j].start
	})

	// Merge overlapping ranges
	var merged []FreshRange
	for _, fr := range sorted {
		if len(merged) == 0 || fr.start > merged[len(merged)-1].end+1 {
			// No overlap, add new range
			merged = append(merged, fr)
		} else {
			// Overlapping or adjacent, extend the last range
			if fr.end > merged[len(merged)-1].end {
				merged[len(merged)-1].end = fr.end
			}
		}
	}

	// Sum up distinct IDs from merged ranges
	count := 0
	for _, fr := range merged {
		count += fr.end - fr.start + 1
	}
	return count
}

func main() {
	input := lib.GetInputPath(lib.InputFile(), 1)
	lines := lib.ReadLines(input)
	freshRanges, ids := parseInput(lines)
	fmt.Println("Part 1:", part1(freshRanges, ids))
	fmt.Println("Part 2:", part2(freshRanges))
}
