package main

import (
	"aoc/lib"
	"fmt"
	"math"
)

func rectangleAreaFromCoords(a, b lib.Coordinate) int {
	width := math.Abs(float64(a.X - b.X))
	height := math.Abs(float64(a.Y - b.Y))
	// include edges
	width++
	height++
	return int(width * height)
}

func isWithinPolygon(point lib.Coordinate, coords []lib.Coordinate) bool {
	n := len(coords)

	angleSum := 0.0
	for i := 0; i < n; i++ {
		// current vertex and next vertex
		v1 := coords[i]
		v2 := coords[(i+1)%n]

		if point.X == v1.X && point.Y == v1.Y {
			// fmt.Printf("  Point %v is exactly on vertex - considering as inside\n", point)
			return true
		}

		// vectors from point to vertices
		dx1 := v1.X - point.X
		dy1 := v1.Y - point.Y
		dx2 := v2.X - point.X
		dy2 := v2.Y - point.Y

		// calculate signed angle between vectors using atan2
		cross := float64(dx1*dy2 - dy1*dx2)
		dot := float64(dx1*dx2 + dy1*dy2)
		angle := math.Atan2(cross, dot)
		angleSum += angle
	}

	return math.Abs(angleSum) > math.Pi
}

func isRectangleWithinPolygon(pair lib.Pair, polygon []lib.Coordinate, cache map[lib.Coordinate]bool) bool {
	checkPoint := func(point lib.Coordinate) bool {
		if result, exists := cache[point]; exists {
			return result
		}
		result := isWithinPolygon(point, polygon)
		cache[point] = result
		return result
	}

	// get rectangle corners
	corners := []lib.Coordinate{
		{X: pair.A.X, Y: pair.A.Y},
		{X: pair.A.X, Y: pair.B.Y},
		{X: pair.B.X, Y: pair.A.Y},
		{X: pair.B.X, Y: pair.B.Y},
	}

	// check if all corners are within polygon
	for _, corner := range corners {
		if !checkPoint(corner) {
			return false
		}
	}

	// Sample points along all 4 edges
	minX, maxX := pair.A.X, pair.B.X
	if minX > maxX {
		minX, maxX = maxX, minX
	}
	minY, maxY := pair.A.Y, pair.B.Y
	if minY > maxY {
		minY, maxY = maxY, minY
	}

	// Sample every Nth point along edges (adjust step for performance vs accuracy)
	step := 1
	width := maxX - minX
	height := maxY - minY

	// For large rectangles, sample less frequently
	if width > 100 || height > 100 {
		step = 10
	}

	// Top and bottom edges (horizontal)
	for x := minX; x <= maxX; x += step {
		if !checkPoint(lib.Coordinate{X: x, Y: minY}) {
			return false
		}
		if !checkPoint(lib.Coordinate{X: x, Y: maxY}) {
			return false
		}
	}
	// Always check the endpoints
	if (maxX-minX)%step != 0 {
		if !checkPoint(lib.Coordinate{X: maxX, Y: minY}) || !checkPoint(lib.Coordinate{X: maxX, Y: maxY}) {
			return false
		}
	}

	// Left and right edges (vertical)
	for y := minY; y <= maxY; y += step {
		if !checkPoint(lib.Coordinate{X: minX, Y: y}) {
			return false
		}
		if !checkPoint(lib.Coordinate{X: maxX, Y: y}) {
			return false
		}
	}
	// Always check the endpoints
	if (maxY-minY)%step != 0 {
		if !checkPoint(lib.Coordinate{X: minX, Y: maxY}) || !checkPoint(lib.Coordinate{X: maxX, Y: maxY}) {
			return false
		}
	}

	return true
}

func part1(coords []lib.Coordinate) int {
	biggest := lib.Pair{Distance: 0}
	for a := 0; a < len(coords)-1; a++ {
		for b := a + 1; b < len(coords); b++ {
			pair := lib.Pair{
				A:        coords[a],
				B:        coords[b],
				Distance: rectangleAreaFromCoords(coords[a], coords[b]),
			}

			if pair.Distance > biggest.Distance {
				biggest = pair
			}
		}
	}

	return biggest.Distance
}

func part2(coords []lib.Coordinate) int {
	cache := make(map[lib.Coordinate]bool)
	biggest := lib.Pair{Distance: 0}
	for a := 0; a < len(coords)-1; a++ {
		for b := a + 1; b < len(coords); b++ {
			pair := lib.Pair{
				A:        coords[a],
				B:        coords[b],
				Distance: rectangleAreaFromCoords(coords[a], coords[b]),
			}

			if !isRectangleWithinPolygon(pair, coords, cache) {
				continue
			}

			if pair.Distance > biggest.Distance {
				biggest = pair
			}
		}
	}

	return biggest.Distance
}

func main() {
	input := lib.GetInputPath(lib.InputFile(), 1)
	coords := lib.ReadCoords(input)
	fmt.Println("Part 1:", part1(coords))
	fmt.Println("Part 2:", part2(coords))
}
