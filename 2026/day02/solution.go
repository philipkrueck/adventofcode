// Package day02 solves Advent of Code 2026, Day 2.
package day02

import (
	_ "embed"
	"strconv"
	"strings"

	"github.com/philipkrueck/adventofcode/internal/registry"
)

//go:embed input.txt
var rawInput string

const waypoints = "roygbvroygbv"

func init() {
	const year, day = 2026, 2
	registry.Register(year, day, 1, Part1, rawInput)
	registry.Register(year, day, 2, Part2, rawInput)
}

func Part1(input string) string {
	program := strings.TrimSpace(input)

	dist := 0
	for i := range program {
		if i == 0 {
			dist += diff(waypoints[0], program[i])
		} else {
			dist += diff(program[i-1], program[i])
		}
	}

	return strconv.Itoa(dist)
}

func Part2(input string) string {
	return ""
}

func diff(p1, p2 byte) int {
	i1 := 0
	for waypoints[i1] != p1 {
		i1++
	}

	i2 := i1 + 1
	for waypoints[i2] != p2 {
		i2++
	}
	return i2 - i1
}
