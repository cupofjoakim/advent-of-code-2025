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

func read_and_parse_input(path string) []instruction {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var instructions []instruction

	fileScanner := bufio.NewScanner(file)
	fileScanner.Split(bufio.ScanLines)

	for fileScanner.Scan() {
		instructions = append(instructions, new_instuction(fileScanner.Text()))
	}

	file.Close()

	return instructions
}

func part1(instructions []instruction) {
	times_at_zero := 0
	position := 50

	for _, inst := range instructions {
		fmt.Printf("Current position: %d\n", position)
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

	fmt.Printf("__Part 1__ Times at zero: %d\n", times_at_zero)
}

func part2(instructions []instruction) {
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
		//		fmt.Println("The dial is rotated ", line, "and points at ", pos)
	}

	fmt.Printf("__Part 2__ Times at zero: %d\n", times_at_zero)
}

func main() {
	inputFile := "test-input.txt"
	if len(os.Args) > 1 && os.Args[1] == "real" {
		inputFile = "input.txt"
	}

	instructions := read_and_parse_input(getInputPath(inputFile))
	//part1(instructions)
	part2(instructions)
}
