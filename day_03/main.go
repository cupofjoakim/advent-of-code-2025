package main

import (
	"aoc/lib"
	"fmt"
)

func findHighestInBank(bank []int) (int, int) {
	highestYet := bank[0]
	position := 0

	for i := 1; i < len(bank); i++ {
		val := bank[i]
		if val > highestYet {
			highestYet = val
			position = i
		}
	}
	return highestYet, position
}

func findJoltageOfBank(bank []int, batteryCount int) int {
	combined := 0
	currentStartIndex := 0

	for i := 0; i < batteryCount; i++ {
		currentBankSlice := bank[currentStartIndex : len(bank)-batteryCount+1+i]

		highest, relativePosition := findHighestInBank(currentBankSlice)

		combined = combined*10 + highest

		currentStartIndex += relativePosition + 1
	}

	return combined
}

func getSumJoltageOfBanks(banks [][]int, batteryCount int) int {
	sum := 0
	for _, bank := range banks {
		sum += findJoltageOfBank(bank, batteryCount)
	}
	return sum
}

func part1(banks [][]int) int {
	return getSumJoltageOfBanks(banks, 2)
}

func part2(banks [][]int) int {
	return getSumJoltageOfBanks(banks, 12)
}

func main() {
	input := lib.GetInputPath(lib.InputFile(), 1)
	banks := lib.ReadDigits(input)
	fmt.Println("Part 1:", part1(banks))
	fmt.Println("Part 2:", part2(banks))
}
