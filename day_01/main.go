package main

import (
	"aoc/lib"
	"fmt"
)

const RANGE = 100
const MIN_POS = 0
const LEFT = -1
const RIGHT = 1

type instruction struct {
	direction int
	steps     int
}

func new_instuction(line string) instruction {
	// line is L53 - instruction should be direction LEFT and steps 53
	var dir int
	if line[0] == 'L' {
		dir = LEFT
	} else {
		dir = RIGHT
	}

	var steps int
	fmt.Sscanf(line[1:], "%d", &steps)

	return instruction{direction: dir, steps: steps}
}

func parseInput(lines []string) []instruction {
	var instructions []instruction
	for _, line := range lines {
		instructions = append(instructions, new_instuction(line))
	}
	return instructions
}

func part1(instructions []instruction) int {
	times_at_zero := 0
	position := 50

	for _, inst := range instructions {
		new_position := position + inst.steps*inst.direction

		new_position_mod := new_position % RANGE

		if new_position_mod < MIN_POS {
			position = new_position_mod + RANGE
		} else if new_position_mod > MIN_POS+RANGE {
			position = new_position_mod
		} else {
			position = new_position_mod
		}

		if position == MIN_POS {
			times_at_zero += 1
		}
	}

	return times_at_zero
}

func part2(instructions []instruction) int {
	times_at_zero := 0
	position := 50

	for _, inst := range instructions {
		prev_position := position
		if inst.steps >= RANGE {
			times_at_zero += inst.steps / RANGE
		}
		position += (inst.steps % RANGE) * inst.direction
		if position > RANGE-1 {
			position -= RANGE
			if position != MIN_POS && prev_position != MIN_POS {
				times_at_zero++
			}
		}
		if position < MIN_POS {
			position += RANGE
			if position != MIN_POS && prev_position != MIN_POS {
				times_at_zero++
			}
		}
		if position == MIN_POS {
			times_at_zero++
		}
	}

	return times_at_zero
}

func main() {
	input := lib.GetInputPath(lib.InputFile(), 1)
	lines := lib.ReadLines(input)
	instructions := parseInput(lines)
	fmt.Println("Part 1:", part1(instructions))
	fmt.Println("Part 2:", part2(instructions))
}
