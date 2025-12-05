package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
)

func getInputPath(filename string) string {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		log.Fatal("Could not get current file path")
	}
	return filepath.Join(filepath.Dir(currentFile), filename)
}

type FreshRange struct {
	start int
	end   int
}

func readAndParseInput(path string) ([]FreshRange, []int) {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var freshRanges []FreshRange
	var ids []int
	hasEncounteredEmptyLine := false

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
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

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return freshRanges, ids
}

func part1(freshRanges []FreshRange, ids []int) {
	var freshIds []int

	for _, id := range ids {
		for _, fr := range freshRanges {
			if id >= fr.start && id <= fr.end {
				freshIds = append(freshIds, id)
				break
			}
		}
	}
	fmt.Println("__PART_1__ Count of Fresh IDs:", len(freshIds))
}

func part2(freshRanges []FreshRange) {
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
	fmt.Println("__PART_2__ Count of possible fresh ids:", count)
}

func main() {
	inputFile := "test-input.txt"
	if len(os.Args) > 1 && os.Args[1] == "real" {
		inputFile = "input.txt"
	}

	freshRanges, ids := readAndParseInput(getInputPath(inputFile))
	part1(freshRanges, ids)
	part2(freshRanges)
}
