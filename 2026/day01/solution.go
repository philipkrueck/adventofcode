// Package day01 solves Advent of Code 2026, Day 1.
package day01

import (
	"cmp"
	_ "embed"
	"maps"
	"slices"
	"strconv"

	"github.com/philipkrueck/adventofcode/internal/parse"
	"github.com/philipkrueck/adventofcode/internal/registry"
)

//go:embed input.txt
var rawInput string

func init() {
	const year, day = 2026, 1
	registry.Register(year, day, 1, Part1, rawInput)
	registry.Register(year, day, 2, Part2, rawInput)
}

func Part1(input string) string {
	ids := idsByFreq(input)
	return strconv.Itoa(product(ids[len(ids)-3:]))
}

func Part2(input string) string {
	ids := idsByFreq(input)
	return strconv.Itoa(product(ids[:3]))
}

func idsByFreq(input string) []int {
	freqs := idFreqs(input)

	ids := slices.Collect(maps.Keys(freqs))
	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Compare(freqs[a], freqs[b])
	})

	return ids
}

func idFreqs(input string) map[int]int {
	freqs := make(map[int]int)

	for line := range parse.LinesSeq(input) {
		num, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		freqs[num]++
	}

	return freqs
}

func product(s []int) int {
	p := 1
	for _, v := range s {
		p *= v
	}
	return p
}
