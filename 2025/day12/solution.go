// Package day12 solves Advent of Code 2025, Day 12.
package day12

import (
	_ "embed"
	"strconv"

	"github.com/philipkrueck/adventofcode/internal/parse"
	"github.com/philipkrueck/adventofcode/internal/registry"
)

//go:embed input.txt
var rawInput string

// Based on Reddit comment: https://www.reddit.com/r/adventofcode/comments/1pkjynl/2025_day_12_day_12_solutions/

func Part1(input string) string {
	lines := parse.Lines(input)
	in := parseInput(lines)

	return strconv.Itoa(countFit(in))
}

func Part2(input string) string {
	return "none"
}

func init() {
	const year, day = 2025, 12
	registry.Register(year, day, 1, Part1, rawInput)
	registry.Register(year, day, 2, Part2, rawInput)
}

func countFit(input Input) (count int) {
	for _, treeArea := range input.treeAreas {
		if willFit(input.presents, treeArea) {
			count++
		}
	}
	return
}

type Input struct {
	presents  [6]Present
	treeAreas []TreeArea
}

type TreeArea struct {
	area          Area
	presentCounts [6]int
}

type Present struct {
	squares int
}

type Area struct {
	w, h int
}

func countPresents(lines []string, startIdx, endIdx int) (counts int) {
	for i := startIdx; i < endIdx; i++ {
		for j := 0; j < 3; j++ {
			if lines[i][j] == '#' {
				counts++
			}
		}
	}
	return
}

func parseInput(lines []string) Input {
	presents := [6]Present{
		{countPresents(lines, 1, 4)},
		{countPresents(lines, 5, 8)},
		{countPresents(lines, 9, 12)},
		{countPresents(lines, 13, 16)},
		{countPresents(lines, 17, 20)},
		{countPresents(lines, 21, 24)},
	}

	treeAreas := []TreeArea{}
	for l := 24; l < len(lines); l++ {
		treeAreas = append(treeAreas, parseTreeArea(lines[l]))
	}

	return Input{
		presents,
		treeAreas,
	}
}

func parseTreeArea(line string) TreeArea {
	wStr := line[:2]
	w, err := strconv.Atoi(wStr)
	if err != nil {
		panic("width assumption incorrect")
	}

	hStr := line[3:5]
	h, err := strconv.Atoi(hStr)
	if err != nil {
		panic("height assumption incorrect")
	}

	presentCounts := [6]int{
		presentCount(line, 7, 9),
		presentCount(line, 10, 12),
		presentCount(line, 13, 15),
		presentCount(line, 16, 18),
		presentCount(line, 19, 21),
		presentCount(line, 22, 24),
	}

	return TreeArea{
		Area{w, h},
		presentCounts,
	}
}

func presentCount(line string, start, end int) int {
	nStr := line[start:end]
	n, err := strconv.Atoi(nStr)
	if err != nil {
		panic("present count index assumption is off")
	}
	return n
}

// how many 3x3 presents fit in a given area
func numFullPresents(area Area) int {
	return (area.w / 3) * (area.h / 3)
}

func (area Area) squares() int {
	return area.w * area.h
}

func willFit(presents [6]Present, treeArea TreeArea) bool {
	totalPresents := 0
	for _, count := range treeArea.presentCounts {
		totalPresents += count
	}

	if totalPresents > numFullPresents(treeArea.area) {
		// definitely impossible
		return false
	}

	totalSquares := 0
	for _, present := range presents {
		totalSquares += present.squares
	}

	if totalSquares > treeArea.area.squares() {
		// definitely impossible
		return false
	}

	// assume there is some way to fit the presents
	return true
}
