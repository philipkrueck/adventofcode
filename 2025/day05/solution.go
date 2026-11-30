// Package day05 solves Advent of Code 2025, Day 5.
package day05

import (
	_ "embed"
	"slices"
	"strconv"
	"strings"

	"github.com/philipkrueck/adventofcode/internal/parse"
	"github.com/philipkrueck/adventofcode/internal/registry"
)

//go:embed input.txt
var rawInput string

type Interval struct {
	Min, Max int
}

func (i Interval) Contains(n int) bool {
	return n >= i.Min && n <= i.Max
}

func (a Interval) Overlaps(b Interval) bool {
	return (a.Min <= b.Min && b.Min <= a.Max) ||
		(b.Min <= a.Min && a.Min <= b.Max)
}

func (a Interval) Merge(b Interval) Interval {
	return Interval{min(a.Min, b.Min), max(a.Max, b.Max)}
}

func (i Interval) Width() int {
	return (i.Max - i.Min) + 1
}

func Part1(input string) string {
	intervals, nums := parseInput(input)
	return strconv.Itoa(countNumbers(nums, intervals))
}

func Part2(input string) string {
	intervals, _ := parseInput(input)
	sortIntervals(intervals)
	return strconv.Itoa(countWidths(mergeIntervals(intervals)))
}

func init() {
	const year, day = 2025, 5
	registry.Register(year, day, 1, Part1, rawInput)
	registry.Register(year, day, 2, Part2, rawInput)
}

func countWidths(intervals []Interval) int {
	count := 0

	for _, i := range intervals {
		count += i.Width()
	}

	return count
}

func mergeIntervals(intervals []Interval) []Interval {
	merged := []Interval{}

	i, j := 0, 1

	for j < len(intervals) {
		curr, next := intervals[i], intervals[j]
		if curr.Overlaps(next) {
			curr = curr.Merge(next)

			if j == len(intervals)-1 {
				merged = append(merged, curr)
			} else {
				intervals[i] = curr
			}

			j++
		} else {
			merged = append(merged, curr)
			i = j
			j++
		}
	}

	return merged
}

func sortIntervals(intervals []Interval) {
	slices.SortFunc(intervals, func(a Interval, b Interval) int {
		return a.Min - b.Min
	})
}

// parseInput splits the input into the ranges section and the IDs section,
// which are separated by a blank line.
func parseInput(input string) ([]Interval, []int) {
	rangesPart, idsPart, _ := strings.Cut(input, "\n\n")

	var intervals []Interval
	for _, line := range parse.Lines(rangesPart) {
		lo, hi, _ := strings.Cut(line, "-")
		intervals = append(intervals, Interval{mustAtoi(lo), mustAtoi(hi)})
	}

	var nums []int
	for _, line := range parse.Lines(idsPart) {
		nums = append(nums, mustAtoi(line))
	}

	return intervals, nums
}

func mustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func countNumbers(nums []int, intervals []Interval) int {
	count := 0

	for _, n := range nums {
		for _, i := range intervals {
			if i.Contains(n) {
				count++
				// fmt.Printf("%d is in %v\n", n, i)
				break
			}
			// fmt.Printf("%d is not in %v\n", n, i)
		}
	}

	return count
}
