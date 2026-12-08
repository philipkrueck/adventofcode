// Package day06 solves Advent of Code 2026, Day 6.
package day06

import (
	_ "embed"
	"strconv"
	"strings"

	"github.com/philipkrueck/adventofcode/internal/parse"
	"github.com/philipkrueck/adventofcode/internal/registry"
)

//go:embed input.txt
var rawInput string

func init() {
	const year, day = 2026, 6
	registry.Register(year, day, 1, Part1, rawInput)
	registry.Register(year, day, 2, Part2, rawInput)
}

func Part1(input string) string {
	graph := parseGraph(input)

	corners := gridCorners(graph)

	middleA := middleNode(graph, corners[0], corners[1])
	middleB := middleNode(graph, corners[2], corners[3])

	return strconv.Itoa(middleNode(graph, middleA, middleB))
}

func gridCorners(graph map[int][]int) [4]int {
	corners := [4]int{}

	for k, v := range graph {
		if len(v) == 2 { // corner has exactly 2 edges
			corners[0] = k
			break
		}
	}

	next := corners[0]
	visited := map[int]bool{next: true}
	for i := 1; i < 4; {
		for _, edge := range graph[next] {
			if visited[edge] {
				continue
			}
			if len(graph[edge]) == 2 {
				next = edge
				visited[edge] = true
				corners[i] = edge
				i++
				break
			}
			if len(graph[edge]) == 3 {
				next = edge
				visited[edge] = true
				break
			}
		}
	}

	return corners
}

func middleNode(graph map[int][]int, a, b int) int {
	type Path struct {
		node int
		path []int
	}

	queue := []Path{
		{node: a, path: []int{a}},
	}

	visited := map[int]bool{a: true}

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]

		for _, edge := range graph[path.node] {
			if edge == b {
				pathBwMiddles := append(path.path, edge)

				return pathBwMiddles[len(pathBwMiddles)/2]
			} else if !visited[edge] {
				visited[edge] = true
				queue = append(queue, Path{
					node: edge, path: append(path.path, edge),
				})
			}
		}

	}

	panic("no path exists between a and b")
}

func mustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func Part2(input string) string {
	return ""
}

func parseGraph(input string) map[int][]int {
	graph := make(map[int][]int)

	for line := range parse.LinesSeq(input) {
		node, edges, ok := strings.Cut(line, "-")
		if !ok {
			panic("input doesn't follow input format")
		}

		n := mustAtoi(node)

		ed := strings.Split(edges, ",")
		edgesInt := make([]int, 0, len(ed))

		for _, e := range ed {
			eI := mustAtoi(e)
			graph[eI] = append(graph[eI], n)
			edgesInt = append(edgesInt, eI)
		}

		graph[n] = append(graph[n], edgesInt...)
	}

	return graph
}
