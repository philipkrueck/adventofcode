// Package day11 solves Advent of Code 2025, Day 11.
package day11

import (
	_ "embed"
	"strconv"
	"strings"

	"github.com/philipkrueck/adventofcode/internal/parse"
	"github.com/philipkrueck/adventofcode/internal/registry"
)

//go:embed input.txt
var rawInput string

func Part1(input string) string {
	lines := parse.Lines(input)

	conns := parseConns(lines)
	cache := make(map[string]int)

	return strconv.Itoa(countPaths(conns, "you", cache))
}

func Part2(input string) string {
	lines := parse.Lines(input)

	conns := parseConns(lines)
	start := Node{"svr", false, false}
	cache := make(map[Node]int)

	return strconv.Itoa(countPathsPart2(conns, start, cache))
}

func init() {
	const year, day = 2025, 11
	registry.Register(year, day, 1, Part1, rawInput)
	registry.Register(year, day, 2, Part2, rawInput)
}

func parseConns(lines []string) map[string][]string {
	conns := make(map[string][]string)

	for _, l := range lines {
		k, v := parseLine(l)
		conns[k] = v
	}

	return conns
}

func parseLine(line string) (string, []string) {
	keySplit := strings.Split(line, ":")
	device := keySplit[0]
	outputs := strings.Split(strings.TrimSpace(keySplit[1]), " ")

	return device, outputs
}

type Node struct {
	node     string
	fft, dac bool
}

func countPaths(nodes map[string][]string, node string, cache map[string]int) int {
	if node == "out" {
		return 1
	}

	if count, ok := cache[node]; ok {
		return count
	}

	var count int
	for _, neighbor := range nodes[node] {
		count += countPaths(nodes, neighbor, cache)
	}

	cache[node] = count
	return count
}

func countPathsPart2(nodes map[string][]string, node Node, cache map[Node]int) int {
	switch node.node {
	case "out":
		if node.dac && node.fft {
			return 1
		}
	case "dac":
		node.dac = true
	case "fft":
		node.fft = true
	}

	if count, ok := cache[node]; ok {
		return count
	}

	var count int
	for _, neighbor := range nodes[node.node] {
		neighborNode := Node{neighbor, node.fft, node.dac}
		count += countPathsPart2(nodes, neighborNode, cache)
	}

	cache[node] = count
	return count
}
