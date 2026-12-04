// Package day03 solves Advent of Code 2026, Day 3.
package day03

import (
	_ "embed"
	"strconv"

	"github.com/philipkrueck/adventofcode/internal/geom"
	"github.com/philipkrueck/adventofcode/internal/parse"
	"github.com/philipkrueck/adventofcode/internal/registry"
)

//go:embed input.txt
var rawInput string

func init() {
	const year, day = 2026, 3
	registry.Register(year, day, 1, Part1, rawInput)
	registry.Register(year, day, 2, Part2, rawInput)
}

func Part1(input string) string {
	grid := parse.Lines(input)

	n := len(grid)
	count := 0

	for y1 := range n - 1 {
		for x1 := range n - 1 {
			p1 := geom.Point{X: x1, Y: y1}

			if !isTree(grid, p1) {
				continue
			}

			for x2 := x1 + 1; x2 < n; x2++ {
				p2 := geom.Point{X: x2, Y: y1}
				if !isTree(grid, p2) {
					continue
				}

				edge := p2.Sub(p1)
				p3 := p1.Add(rot(edge))
				p4 := p2.Add(rot(edge))

				if !inBounds(p3, n) || !inBounds(p4, n) {
					continue
				}

				if isTree(grid, p3) && isTree(grid, p4) {
					count++
				}
			}
		}
	}

	return strconv.Itoa(count)
}

func Part2(input string) string {
	grid := parse.Lines(input)

	n := len(grid)
	count := 0

	for y1 := range n - 1 {
		for x1 := range n - 1 {
			p1 := geom.Point{X: x1, Y: y1}
			if !isTree(grid, p1) {
				continue
			}

			for x2 := x1 + 1; x2 < n; x2++ {
				for y2 := y1; y2 < n; y2++ {
					p2 := geom.Point{X: x2, Y: y2}
					if !isTree(grid, p2) {
						continue
					}

					edge := p2.Sub(p1)
					p3 := p1.Add(rot(edge))
					p4 := p2.Add(rot(edge))

					if !inBounds(p3, n) || !inBounds(p4, n) {
						continue
					}

					if isTree(grid, p3) && isTree(grid, p4) {
						count++
					}
				}
			}
		}
	}

	return strconv.Itoa(count)
}

func isTree(grid []string, at geom.Point) bool {
	const tree = '#'
	return grid[at.Y][at.X] == tree
}

func inBounds(p geom.Point, side int) bool {
	return p.X >= 0 && p.X < side && p.Y >= 0 && p.Y < side
}

func rot(p geom.Point) geom.Point {
	return geom.Point{X: -p.Y, Y: p.X}
}
