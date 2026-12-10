// Package day06 solves Advent of Code 2026, Day 6.
package day06

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/philipkrueck/adventofcode/internal/geom"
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

func Part2(input string) string {
	const goalNode = 2026
	puzzlePositions := [3]geom.Point{{X: 47, Y: 30}, {X: 29, Y: 59}, {X: 56, Y: 35}}

	return goalNodePosition(input, puzzlePositions, goalNode)
}

func parseGraph(input string) map[int][]int {
	graph := make(map[int][]int)

	for line := range parse.LinesSeq(input) {
		partA, partB, ok := strings.Cut(line, "-")
		if !ok {
			panic("input doesn't follow expected format")
		}

		node := mustAtoi(partA)

		edgesStr := strings.Split(partB, ",")
		edges := make([]int, 0, len(edgesStr))

		for _, edgeStr := range edgesStr {
			edge := mustAtoi(edgeStr)
			graph[edge] = append(graph[edge], node)
			edges = append(edges, edge)
		}

		graph[node] = append(graph[node], edges...)
	}

	return graph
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
			if visited[edge] || len(graph[edge]) == 4 {
				continue
			}
			visited[edge] = true
			next = edge
			if len(graph[edge]) == 2 {
				corners[i] = edge
				i++
			}
			break
		}
	}

	return corners
}

func middleNode(graph map[int][]int, a, b int) int {
	path := findPath(graph, a, b)
	return path[len(path)/2]
}

func findPath(graph map[int][]int, start, end int) []int {
	prev := map[int]int{start: start}
	queue := []int{start}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		if node == end {
			path := []int{end}
			for node != start {
				node = prev[node]
				path = append(path, node)
			}
			slices.Reverse(path)
			return path
		}

		for _, edge := range graph[node] {
			if _, seen := prev[edge]; seen {
				continue
			}
			prev[edge] = node
			queue = append(queue, edge)
		}
	}

	panic("no path exists between a and b")
}

func goalNodePosition(input string, puzzlePositions [3]geom.Point, goalNode int) string {
	graph := parseGraph(input)

	coords := nodeCoordinates(graph)

	oneTwo, oneThree := relativeCoordinates(coords[1], coords[2], coords[3])
	puzzleOneTwo, puzzleOneThree := relativeCoordinates(puzzlePositions[0], puzzlePositions[1], puzzlePositions[2])

	transform := findTransform(oneTwo, oneThree, puzzleOneTwo, puzzleOneThree)

	oneToGoal := coords[goalNode].Sub(coords[1])

	goalPosition := puzzlePositions[0].Add(transform(oneToGoal))

	return fmt.Sprintf("%d,%d", goalPosition.X, goalPosition.Y)
}

func relativeCoordinates(one, two, three geom.Point) (geom.Point, geom.Point) {
	return two.Sub(one), three.Sub(one)
}

func nodeCoordinates(graph map[int][]int) map[int]geom.Point {
	corners := gridCorners(graph)
	firstRow := findPath(graph, corners[0], corners[1])
	lastRow := findPath(graph, corners[3], corners[2])

	coords := make(map[int]geom.Point, len(firstRow)*len(firstRow))
	for col := range firstRow {
		path := findPath(graph, firstRow[col], lastRow[col])
		start := geom.UnitRight.Scale(col)

		for j, curr := range path {
			coords[curr] = start.Add(geom.UnitDown.Scale(j))
		}
	}

	return coords
}

func findTransform(oneTwo, oneThree, puzzleOneTwo, puzzleOneThree geom.Point) func(geom.Point) geom.Point {
	transforms := [8]func(geom.Point) geom.Point{
		func(p geom.Point) geom.Point { return geom.Point{X: p.X, Y: p.Y} },
		func(p geom.Point) geom.Point { return geom.Point{X: -p.X, Y: p.Y} },
		func(p geom.Point) geom.Point { return geom.Point{X: p.X, Y: -p.Y} },
		func(p geom.Point) geom.Point { return geom.Point{X: -p.X, Y: -p.Y} },
		func(p geom.Point) geom.Point { return geom.Point{X: p.Y, Y: p.X} },
		func(p geom.Point) geom.Point { return geom.Point{X: -p.Y, Y: p.X} },
		func(p geom.Point) geom.Point { return geom.Point{X: p.Y, Y: -p.X} },
		func(p geom.Point) geom.Point { return geom.Point{X: -p.Y, Y: -p.X} },
	}

	for _, t := range transforms {
		if t(oneTwo) == puzzleOneTwo && t(oneThree) == puzzleOneThree {
			return t
		}
	}

	panic("no transform works")
}

func mustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}
