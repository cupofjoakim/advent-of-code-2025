package main

import (
	"aoc/lib"
	"fmt"
	"strconv"
	"strings"
)

type Machine struct {
	StartMask   int
	ButtonMasks []int
	Buttons     [][]int
	JoltageReqs []int
}

func toBitmask(positions []int) int {
	mask := 0
	for _, pos := range positions {
		mask |= 1 << pos
	}
	return mask
}

// parseMachine parses a line like "[#..#.] (0,2) (1,3) {3,7}" into a Machine.
func parseMachine(line string) *Machine {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}

	parts := strings.Fields(line)
	if len(parts) < 2 {
		return nil
	}

	// Parse initial light state from "[#..#.]"
	lightStr := strings.Trim(parts[0], "[]")
	litPositions := []int{}
	for i, ch := range lightStr {
		if ch == '#' {
			litPositions = append(litPositions, i)
		}
	}

	// Parse button definitions from "(0,2) (1,3) ..."
	buttonDefs := parts[1 : len(parts)-1]
	buttons := [][]int{}
	buttonMasks := []int{}
	for _, def := range buttonDefs {
		def = strings.Trim(def, "()")
		if def == "" {
			continue
		}
		positions := []int{}
		for _, numStr := range strings.Split(def, ",") {
			num, err := strconv.Atoi(numStr)
			if err != nil {
				continue
			}
			positions = append(positions, num)
		}
		buttons = append(buttons, positions)
		buttonMasks = append(buttonMasks, toBitmask(positions))
	}

	// Parse joltage requirements from "{3,7}"
	joltageReqs := []int{}
	joltageStr := strings.Trim(parts[len(parts)-1], "{}")
	for _, numStr := range strings.Split(joltageStr, ",") {
		num, err := strconv.Atoi(numStr)
		if err != nil {
			continue
		}
		joltageReqs = append(joltageReqs, num)
	}

	return &Machine{
		StartMask:   toBitmask(litPositions),
		Buttons:     buttons,
		ButtonMasks: buttonMasks,
		JoltageReqs: joltageReqs,
	}
}

// MinPressesToAllOff uses BFS to find the minimum button presses to turn all lights off.
func (m *Machine) MinPressesToAllOff() int {
	const targetMask = 0 // All lights off

	visited := map[int]bool{m.StartMask: true}
	frontier := []int{m.StartMask}
	presses := 0

	for len(frontier) > 0 {
		// Check if we've reached the target
		for _, state := range frontier {
			if state == targetMask {
				return presses
			}
		}

		// Expand frontier by pressing each button
		nextFrontier := []int{}
		for _, state := range frontier {
			for _, button := range m.ButtonMasks {
				nextState := state ^ button
				if !visited[nextState] {
					visited[nextState] = true
					nextFrontier = append(nextFrontier, nextState)
				}
			}
		}
		frontier = nextFrontier
		presses++

		if presses > 100000 {
			fmt.Println("Warning: Too many iterations, breaking")
			return presses
		}
	}

	return presses
}

// LinearSystem represents a system of linear equations in row echelon form.
// Used to solve: "how many times to press each button to achieve target joltages?"
type LinearSystem struct {
	Matrix    [][]int // Augmented matrix [coefficients | constants]
	PivotCols []int   // Column indices that have pivots (bound variables)
	FreeVars  []int   // Column indices without pivots (free variables)
	NumVars   int     // Number of variables (buttons)
}

// buildCoefficientMatrix creates the augmented matrix for the joltage system.
// Each row i represents: sum of (button presses * affects_position_i) = joltage[i]
func buildCoefficientMatrix(buttons [][]int, joltages []int) [][]int {
	numButtons := len(buttons)
	numPositions := len(joltages)

	matrix := make([][]int, numPositions)
	for pos := range matrix {
		row := make([]int, numButtons+1)

		// For each button, check if it affects this position
		for btnIdx, btnPositions := range buttons {
			for _, affectedPos := range btnPositions {
				if affectedPos == pos {
					row[btnIdx] = 1
					break
				}
			}
		}

		// Last column is the target joltage for this position
		row[numButtons] = joltages[pos]
		matrix[pos] = row
	}

	return matrix
}

// NewLinearSystem creates and reduces a system from buttons and joltage requirements.
func NewLinearSystem(buttons [][]int, joltages []int) *LinearSystem {
	matrix := buildCoefficientMatrix(buttons, joltages)
	ls := &LinearSystem{
		Matrix:  matrix,
		NumVars: len(buttons),
	}
	ls.reduce()
	return ls
}

// reduce performs Gaussian elimination to get row echelon form.
func (ls *LinearSystem) reduce() {
	if len(ls.Matrix) == 0 {
		return
	}

	numRows := len(ls.Matrix)
	numCols := len(ls.Matrix[0]) - 1 // Exclude augmented column

	// Make a copy to avoid mutating original
	mat := make([][]int, numRows)
	for i := range ls.Matrix {
		mat[i] = make([]int, len(ls.Matrix[i]))
		copy(mat[i], ls.Matrix[i])
	}

	currentRow := 0
	for col := 0; col < numCols && currentRow < numRows; col++ {
		// Find pivot row
		pivotRow := -1
		for row := currentRow; row < numRows; row++ {
			if mat[row][col] != 0 {
				pivotRow = row
				break
			}
		}

		if pivotRow == -1 {
			continue // No pivot in this column - it's a free variable
		}

		// Swap to bring pivot to current row
		mat[currentRow], mat[pivotRow] = mat[pivotRow], mat[currentRow]
		ls.PivotCols = append(ls.PivotCols, col)

		// Eliminate below pivot
		for row := currentRow + 1; row < numRows; row++ {
			if mat[row][col] != 0 {
				factor := mat[row][col]
				pivotVal := mat[currentRow][col]

				for j := col; j < len(mat[row]); j++ {
					mat[row][j] = mat[row][j]*pivotVal - mat[currentRow][j]*factor
				}
			}
		}

		currentRow++
	}

	ls.Matrix = mat

	// Identify free variables (columns without pivots)
	pivotSet := make(map[int]bool)
	for _, col := range ls.PivotCols {
		pivotSet[col] = true
	}
	for i := 0; i < ls.NumVars; i++ {
		if !pivotSet[i] {
			ls.FreeVars = append(ls.FreeVars, i)
		}
	}
}

// Solve attempts to find a non-negative integer solution given values for free variables.
// Returns nil if no valid solution exists for these free values.
func (ls *LinearSystem) Solve(freeValues []int) []int {
	solution := make([]int, ls.NumVars)

	// Assign free variable values
	for i, varIdx := range ls.FreeVars {
		if i < len(freeValues) {
			solution[varIdx] = freeValues[i]
		}
	}

	// Back-substitution: solve for pivot variables from bottom up
	for i := len(ls.PivotCols) - 1; i >= 0; i-- {
		row := i
		col := ls.PivotCols[i]

		// Start with the constant term (right-hand side)
		total := ls.Matrix[row][ls.NumVars]

		// Subtract contributions from variables already solved
		for j := col + 1; j < ls.NumVars; j++ {
			total -= ls.Matrix[row][j] * solution[j]
		}

		pivotCoeff := ls.Matrix[row][col]
		if pivotCoeff == 0 {
			return nil // Degenerate system
		}

		// Must divide evenly for integer solution
		if total%pivotCoeff != 0 {
			return nil
		}

		val := total / pivotCoeff
		if val < 0 {
			return nil // Need non-negative solution
		}

		solution[col] = val
	}

	return solution
}

// VerifySolution checks that a solution actually satisfies the original constraints.
func VerifySolution(buttons [][]int, joltages []int, solution []int) bool {
	for pos, targetJoltage := range joltages {
		actual := 0
		for btnIdx, presses := range solution {
			if presses <= 0 {
				continue
			}
			for _, affectedPos := range buttons[btnIdx] {
				if affectedPos == pos {
					actual += presses
					break
				}
			}
		}
		if actual != targetJoltage {
			return false
		}
	}
	return true
}

// sumSlice returns the sum of all elements in a slice.
func sumSlice(s []int) int {
	total := 0
	for _, v := range s {
		total += v
	}
	return total
}

// MinPressesForJoltages finds the minimum total button presses to achieve target joltages.
func (m *Machine) MinPressesForJoltages() int {
	system := NewLinearSystem(m.Buttons, m.JoltageReqs)

	bestSum := -1
	var bestSolution []int

	// tryCandidate evaluates a potential solution
	tryCandidate := func(freeValues []int) {
		solution := system.Solve(freeValues)
		if solution == nil {
			return
		}

		// Verify solution (guards against numerical issues)
		if !VerifySolution(m.Buttons, m.JoltageReqs, solution) {
			return
		}

		total := sumSlice(solution)
		if bestSum == -1 || total < bestSum {
			bestSum = total
			bestSolution = solution
		}
	}

	// Determine search bounds based on max joltage requirement
	maxJoltage := 0
	for _, j := range m.JoltageReqs {
		if j > maxJoltage {
			maxJoltage = j
		}
	}

	// Search over free variable space
	switch len(system.FreeVars) {
	case 0:
		tryCandidate([]int{})

	case 1:
		bound := maxJoltage * 3
		for v := 0; v <= bound; v++ {
			if bestSum != -1 && v > bestSum {
				break
			}
			tryCandidate([]int{v})
		}

	case 2:
		bound := max(maxJoltage, 200)
		for v1 := 0; v1 <= bound; v1++ {
			for v2 := 0; v2 <= bound; v2++ {
				if bestSum != -1 && v1+v2 > bestSum {
					continue
				}
				tryCandidate([]int{v1, v2})
			}
		}

	case 3:
		for v1 := 0; v1 < 250; v1++ {
			for v2 := 0; v2 < 250; v2++ {
				for v3 := 0; v3 < 250; v3++ {
					if bestSum != -1 && v1+v2+v3 > bestSum {
						continue
					}
					tryCandidate([]int{v1, v2, v3})
				}
			}
		}

	case 4:
		for v1 := 0; v1 < 30; v1++ {
			for v2 := 0; v2 < 30; v2++ {
				for v3 := 0; v3 < 30; v3++ {
					for v4 := 0; v4 < 30; v4++ {
						if bestSum != -1 && v1+v2+v3+v4 > bestSum {
							continue
						}
						tryCandidate([]int{v1, v2, v3, v4})
					}
				}
			}
		}

	default:
		// Fallback: try all zeros for free vars
		tryCandidate(make([]int, len(system.FreeVars)))
	}

	if bestSolution == nil {
		return 0
	}

	return bestSum
}

func part1(lines []string) int {
	totalPresses := 0
	for _, line := range lines {
		machine := parseMachine(line)
		totalPresses += machine.MinPressesToAllOff()
	}
	return totalPresses
}

func part2(lines []string) int {
	totalPresses := 0
	for _, line := range lines {
		machine := parseMachine(line)
		totalPresses += machine.MinPressesForJoltages()
	}
	return totalPresses
}

func main() {
	input := lib.GetInputPath(lib.InputFile(), 1)
	lines := lib.ReadLines(input)
	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}
