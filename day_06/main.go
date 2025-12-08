package main

import (
	"aoc/lib"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const (
	Multiply = "*"
	Addition = "+"
)

var numberLineRE = regexp.MustCompile(`^\s*\d`)

func parseInput(lines []string) ([][]int, []string, []string) {
	rowOfNumbers := make([][]int, 0)
	calcs := make([]string, 0)
	part2Strings := make([]string, 0)

	for _, line := range lines {
		if line == "" {
			continue
		}

		if numberLineRE.MatchString(line) {
			fields := strings.Fields(line)
			thisRow := make([]int, 0, len(fields))

			part2Strings = append(part2Strings, line)

			for _, n := range fields {
				v, _ := strconv.Atoi(n)
				thisRow = append(thisRow, v)
			}

			rowOfNumbers = append(rowOfNumbers, thisRow)
		} else {
			for _, r := range line {
				if r == '+' || r == '*' {
					calcs = append(calcs, string(r))
				}
			}
		}
	}

	return rowOfNumbers, calcs, part2Strings
}

func part1(lines []string) int {
	rowOfNumbers, calcs, _ := parseInput(lines)
	answer := 0

	for col := 0; col < len(calcs); col++ {
		runningTotal := rowOfNumbers[0][col]

		for row := 1; row < len(rowOfNumbers); row++ {
			secondVal := rowOfNumbers[row][col]

			switch calcs[col] {
			case Multiply:
				runningTotal *= secondVal
			case Addition:
				runningTotal += secondVal
			}
		}

		answer += runningTotal
	}

	return answer
}

func part2(lines []string) int {
	_, calcs, part2Strings := parseInput(lines)
	part2Nums := make([]int, 0)

	for i := len(part2Strings[0]) - 1; i >= 0; i-- {
		runningTotal := 0
		for j := 0; j < len(part2Strings); j++ {
			blah := 0
			if part2Strings[j][i] != ' ' {
				blah, _ = strconv.Atoi(string(part2Strings[j][i]))
				runningTotal = runningTotal*10 + blah
			}
		}
		part2Nums = append(part2Nums, runningTotal)
	}

	coi := 1
	currentOperand := calcs[len(calcs)-coi]
	answer := 0
	runningTotal := math.MaxInt

	for _, n := range part2Nums {
		if n == 0 {
			coi++
			if coi <= len(calcs) {
				currentOperand = calcs[len(calcs)-coi]
			}
			answer += runningTotal
			runningTotal = math.MaxInt
			continue
		} else {
			if runningTotal == math.MaxInt {
				runningTotal = n
			} else {
				switch currentOperand {
				case Multiply:
					runningTotal *= n
				case Addition:
					runningTotal += n
				}
			}
		}
	}
	answer += runningTotal

	return answer
}

func main() {
	input := lib.GetInputPath(lib.InputFile(), 1)
	lines := lib.ReadLines(input)

	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}
