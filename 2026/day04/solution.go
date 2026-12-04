// Package day04 solves Advent of Code 2026, Day 4.
package day04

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
	const year, day = 2026, 4
	registry.Register(year, day, 1, Part1, rawInput)
	registry.Register(year, day, 2, Part2, rawInput)
}

func Part1(input string) string {
	total := 0
	for barcode := range parse.LinesSeq(input) {
		total += minInstructions(barcode)
	}

	return strconv.Itoa(total)
}

func Part2(input string) string {
	barcode := strings.Join(parse.Lines(input), "")
	return strconv.Itoa(minInstructions(barcode))
}

func minInstructions(barcode string) int {
	for p := 1; p < len(barcode); p++ {
		if fitsPeriod(barcode, p) {
			return p
		}
	}
	return len(barcode)
}

func fitsPeriod(barcode string, p int) bool {
	instr := make([]byte, p)

	for i := range barcode {
		c := barcode[i]
		if c == '?' {
			continue
		}

		slot := &instr[i%p]

		if *slot == 0 {
			*slot = c
		} else if *slot != c {
			return false
		}
	}
	return true
}
