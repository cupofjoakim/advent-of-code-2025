package main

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

func readAndParseInput(path string) [][]int {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var banks [][]int

	fileScanner := bufio.NewScanner(file)

	for fileScanner.Scan() {
		line := fileScanner.Text()
		// convert each character to int and append to instructions

		var bank []int
		for _, char := range line {
			bank = append(bank, int(char-'0'))
		}
		banks = append(banks, bank)
	}

	if err := fileScanner.Err(); err != nil {
		log.Fatal(err)
	}

	return banks
}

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

func part1(banks [][]int) {
	sum := getSumJoltageOfBanks(banks, 2)
	fmt.Println("__PART_1__ Sum of results:", sum)
}

func part2(banks [][]int) {
	sum := getSumJoltageOfBanks(banks, 12)
	fmt.Println("__PART_2__ Sum of results:", sum)
}

func main() {
	inputFile := "test-input.txt"
	if len(os.Args) > 1 && os.Args[1] == "real" {
		inputFile = "input.txt"
	}

	banks := readAndParseInput(getInputPath(inputFile))
	part1(banks)
	part2(banks)
}
