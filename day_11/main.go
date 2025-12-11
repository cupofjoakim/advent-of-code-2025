package main

import (
	"aoc/lib"
	"fmt"
	"os"
	"strings"
)

type Graph map[string][]string

// SimplePathMemo: device -> path count from that device to destination
type SimplePathMemo map[string]int

// ViaPathMemo: device -> visited bitmask -> path count
type ViaPathMemo map[string]map[int]int

func parseGraph(lines []string) Graph {
	graph := make(Graph)
	for _, line := range lines {
		parts := strings.Split(line, ":")
		device := parts[0]
		outputs := strings.Fields(parts[1])
		graph[device] = outputs
	}
	return graph
}

func countPaths(graph Graph, fromId, toId string, memo SimplePathMemo) int {
	if fromId == toId {
		return 1
	}
	if count, ok := memo[fromId]; ok {
		return count
	}

	count := 0
	for _, output := range graph[fromId] {
		count += countPaths(graph, output, toId, memo)
	}

	memo[fromId] = count
	return count
}

func countPathsVia(graph Graph, fromId, toId string, required map[string]int, visited int, memo ViaPathMemo) int {
	if memo[fromId] == nil {
		memo[fromId] = make(map[int]int)
	}

	if count, ok := memo[fromId][visited]; ok {
		return count
	}

	if i, ok := required[fromId]; ok {
		visited |= (1 << i)
	}

	if fromId == toId {
		// All required devices visited?
		// (1 << 2) - 1 = 0b11, i.e. both bits are set for two required devices
		if visited == (1<<len(required))-1 {
			return 1
		}
		return 0
	}

	count := 0
	for _, output := range graph[fromId] {
		count += countPathsVia(graph, output, toId, required, visited, memo)
	}

	memo[fromId][visited] = count
	return count
}

func part1(lines []string) int {
	graph := parseGraph(lines)
	return countPaths(graph, "you", "out", make(SimplePathMemo))
}

func part2(lines []string) int {
	graph := parseGraph(lines)
	required := map[string]int{"dac": 0, "fft": 1}
	return countPathsVia(graph, "svr", "out", required, 0, make(ViaPathMemo))
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "real" {
		lines := lib.ReadLines(lib.GetInputPath("input.txt", 1))
		fmt.Println("Part 1:", part1(lines))
		fmt.Println("Part 2:", part2(lines))
	} else {
		fmt.Println("Part 1:", part1(lib.ReadLines(lib.GetInputPath("test-input.txt", 1))))
		fmt.Println("Part 2:", part2(lib.ReadLines(lib.GetInputPath("test-input2.txt", 1))))
	}
}
