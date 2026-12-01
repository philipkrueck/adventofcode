// Package day01 solves Advent of Code 2026, Day 1.
package day01

import (
	_ "embed"
	"strconv"

	"github.com/philipkrueck/adventofcode/internal/parse"
	"github.com/philipkrueck/adventofcode/internal/registry"
)

//go:embed input.txt
var rawInput string

func init() {
	const day, year = 1, 2026
	registry.Register(year, day, 1, Part1, rawInput)
	registry.Register(year, day, 2, Part2, rawInput)
}

func Part1(input string) string {
	freqs := make(map[int]int)

	for line := range parse.LinesSeq(input) {
		num, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		freqs[num]++
	}

	var (
		k1 int
		k2 int
		k3 int
		v1 int
		v2 int
		v3 int
	)

	for id, freq := range freqs {
		if freq > v1 {
			v3, v2, v1 = v2, v1, freq
			k3, k2, k1 = k2, k1, id
		} else if freq > v2 {
			v3, v2 = v2, freq
			k3, k2 = k2, id
		} else if freq > v3 {
			v3 = freq
			k3 = id
		}
	}

	return strconv.Itoa(k1 * k2 * k3)
}

// How to sort a map by the values

func Part2(input string) string {
	return ""
}
