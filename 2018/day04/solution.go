// Package day04 solves Advent of Code 2018, Day 4.
package day04

import (
	_ "embed"

	"github.com/philipkrueck/adventofcode/internal/registry"
)

//go:embed input.txt
var rawInput string

func Part1(input string) string {
	return "1"
}

func Part2(input string) string {
	return "1"
}

func init() {
	const day, year = 4, 2018
	registry.Register(year, day, 1, Part1, rawInput)
	registry.Register(year, day, 2, Part2, rawInput)
}
