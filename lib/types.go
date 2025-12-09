package lib

import "fmt"

type Coordinate struct {
	X int
	Y int
}

func (c Coordinate) DistanceTo(other Coordinate) int {
	dx := c.X - other.X
	dy := c.Y - other.Y
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	return dx + dy
}

type Pair struct {
	A        Coordinate
	B        Coordinate
	Distance int
}

// Range represents an inclusive integer range [Start, End].
type Range struct {
	Start int
	End   int
}

// Contains returns true if n is within the range (inclusive).
func (r Range) Contains(n int) bool {
	return n >= r.Start && n <= r.End
}

// Length returns the number of integers in the range.
func (r Range) Length() int {
	return r.End - r.Start + 1
}

// Overlaps returns true if this range overlaps with another.
func (r Range) Overlaps(other Range) bool {
	return r.Start <= other.End && other.Start <= r.End
}

// ParseRange parses a string like "10-20" into a Range.
func ParseRange(s string) Range {
	var start, end int
	fmt.Sscanf(s, "%d-%d", &start, &end)
	return Range{Start: start, End: end}
}
