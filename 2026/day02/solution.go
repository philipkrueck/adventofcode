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

const waypoints = "roygbv"

func init() {
	const year, day = 2026, 2
	registry.Register(year, day, 1, Part1, rawInput)
	registry.Register(year, day, 2, Part2, rawInput)
}

func Part1(input string) string {
	program := strings.TrimSpace(input)

	return strconv.Itoa(distance(program))
}

func Part2(input string) string {
	program := rearrange(strings.TrimSpace(input))

	return strconv.Itoa(distance(program))
}

func distance(program string) (d int) {
	prev := waypoints[0]
	for _, b := range []byte(program) {
		d += diff(prev, b)
		prev = b
	}
	return
}

func diff(p1, p2 byte) int {
	n := len(waypoints)
	if p1 == p2 {
		return n
	}
	i1 := strings.IndexByte(waypoints, p1)
	i2 := strings.IndexByte(waypoints, p2)

	return (i2 - i1 + n) % n
}

func rearrange(program string) string {
	var newProgram strings.Builder
	newProgram.Grow(len(program))

	// colors arranged such that distance between each waypoint is maximized (5 each)
	const rearranged = "rvbgyo"

	for _, c := range rearranged {
		n := strings.Count(program, string(c))
		newProgram.WriteString(strings.Repeat(string(c), n))
	}

	return newProgram.String()
}
