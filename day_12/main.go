package main

import (
	"aoc/lib"
	"fmt"
	"strconv"
	"strings"
)

type Region struct {
	x, y     int
	presents []int
}

func RegionFromString(s string) Region {
	parts := strings.Fields(s)
	size := strings.Split(strings.Trim(parts[0], ":"), "x")

	region := Region{
		x:        lib.ValOrPanic(strconv.Atoi(size[0])),
		y:        lib.ValOrPanic(strconv.Atoi(size[1])),
		presents: make([]int, 0, len(parts)-1),
	}

	for _, present := range parts[1:] {
		region.presents = append(region.presents, lib.ValOrPanic(strconv.Atoi(present)))
	}

	return region
}

func MakePresentsAndRegions(fileContents string) ([]int, []Region) {
	presents := make([]int, 0)
	regions := make([]Region, 0)
	sections := strings.SplitSeq(strings.Trim(fileContents, "\n"), "\n\n")

	for section := range sections {

		// if section contains an 'x', it's a region due to the format "WxH: ..."
		if strings.Contains(section, "x") {
			for r := range strings.SplitSeq(section, "\n") {
				regions = append(regions, RegionFromString(r))
			}
			continue
		}

		// every other section is a present
		presentCount := 0
		for line := range strings.SplitSeq(section, "\n") {
			for _, char := range line {
				if char == '#' {
					presentCount++
				}
			}
		}

		presents = append(presents, presentCount)
	}
	return presents, regions
}

func part1(fileContents string) int {
	presents, regions := MakePresentsAndRegions(fileContents)
	result := 0

	// for each region, count how many presents fit inside
	// and compare to the area of the region
	// if area > count, increment result
	// naive implementation, but works
	for _, region := range regions {
		count := 0
		regionSize := region.x * region.y

		for i, present := range region.presents {
			count += presents[i] * present
		}

		if regionSize > count {
			result++
		}
	}

	return result
}

func main() {
	input := lib.GetInputPath(lib.InputFile(), 1)
	content := lib.ReadFile(input)
	fmt.Println("Part 1:", part1(content))
	// No part 2 for this day
}
