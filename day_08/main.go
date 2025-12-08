package main

import (
	"aoc/lib"
	"fmt"
	"os"
	"slices"
	"sort"
)

type Node struct {
	X, Y, Z int
}

type Pair struct {
	nodeA    Node
	nodeB    Node
	distance int
}

type Circuit []Node

func (n1 Node) distanceTo(n2 Node) int {
	dx := n2.X - n1.X
	dy := n2.Y - n1.Y
	dz := n2.Z - n1.Z
	return dx*dx + dy*dy + dz*dz
}

func (c Circuit) contains(node Node) bool {
	return slices.Contains(c, node)
}

func parseNodes(lines []string) []Node {
	nodes := make([]Node, 0, len(lines))
	for _, line := range lines {
		var x, y, z int
		fmt.Sscanf(line, "%d,%d,%d", &x, &y, &z)
		nodes = append(nodes, Node{X: x, Y: y, Z: z})
	}
	return nodes
}

func getConnectN() int {
	if len(os.Args) > 1 && os.Args[1] == "real" {
		return 1000
	}
	return 10
}

func getNClosestPairs(nodes []Node, n int) []Pair {
	pairs := make([]Pair, 0, n)
	for a := 0; a < len(nodes)-1; a++ {
		for b := a + 1; b < len(nodes); b++ {
			pair := Pair{
				nodeA:    nodes[a],
				nodeB:    nodes[b],
				distance: nodes[a].distanceTo(nodes[b]),
			}
			// Insert in sorted order
			idx := sort.Search(len(pairs), func(i int) bool {
				return pairs[i].distance > pair.distance
			})
			pairs = append(pairs, Pair{})
			copy(pairs[idx+1:], pairs[idx:])
			pairs[idx] = pair
			if len(pairs) > n {
				pairs = pairs[:n]
			}
		}
	}
	return pairs
}

func findCircuit(circuits []Circuit, node Node) int {
	for idx, circuit := range circuits {
		if circuit.contains(node) {
			return idx
		}
	}
	return -1
}

func connectPair(circuits []Circuit, pair Pair) []Circuit {
	idxA := findCircuit(circuits, pair.nodeA)
	idxB := findCircuit(circuits, pair.nodeB)

	switch {
	case idxA == -1 && idxB == -1:
		// Neither contained: create new circuit
		circuits = append(circuits, Circuit{pair.nodeA, pair.nodeB})
	case idxA == idxB:
		// Both in same circuit: do nothing
	case idxA != -1 && idxB == -1:
		// A contained, B not: add B to A's circuit
		circuits[idxA] = append(circuits[idxA], pair.nodeB)
	case idxA == -1 && idxB != -1:
		// B contained, A not: add A to B's circuit
		circuits[idxB] = append(circuits[idxB], pair.nodeA)
	default:
		// Both in different circuits: merge
		circuits[idxA] = append(circuits[idxA], circuits[idxB]...)
		circuits = append(circuits[:idxB], circuits[idxB+1:]...)
	}
	return circuits
}

func countNodes(circuits []Circuit) int {
	total := 0
	for _, c := range circuits {
		total += len(c)
	}
	return total
}

func part1(nodes []Node) int {
	connectN := getConnectN()
	pairs := getNClosestPairs(nodes, connectN)

	var circuits []Circuit
	for _, pair := range pairs {
		circuits = connectPair(circuits, pair)
	}

	lengths := make([]int, len(circuits))
	for i, circuit := range circuits {
		lengths[i] = len(circuit)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(lengths)))

	return lengths[0] * lengths[1] * lengths[2]
}

func part2(nodes []Node) int {
	connectN := getConnectN()
	var circuits []Circuit
	var lastPair Pair

	i := 0
	for countNodes(circuits) < len(nodes) {
		pairs := getNClosestPairs(nodes, connectN)

		for i < len(pairs) && countNodes(circuits) < len(nodes) {
			prevCount := countNodes(circuits)
			circuits = connectPair(circuits, pairs[i])
			if countNodes(circuits) > prevCount {
				lastPair = pairs[i]
			}
			i++
		}
		connectN *= 2
	}

	return lastPair.nodeA.X * lastPair.nodeB.X
}

func main() {
	input := lib.GetInputPath(lib.InputFile(), 1)
	lines := lib.ReadLines(input)
	nodes := parseNodes(lines)

	fmt.Println("Part 1:", part1(nodes))
	fmt.Println("Part 2:", part2(nodes))
}
