package day06

import (
	"testing"

	"github.com/philipkrueck/adventofcode/internal/geom"
)

const example = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

func TestSolvePart1(t *testing.T) {
	want := "6"
	if got := Part1(example); got != want {
		t.Errorf("got: %q; want: %q", got, want)
	}
}

func TestSolvePart2(t *testing.T) {
	const goalNode = 7
	puzzlePositions := [3]geom.Point{{X: 11, Y: 20}, {X: 10, Y: 22}, {X: 12, Y: 20}}
	const want = "12,22"

	if got := goalNodePosition(example, puzzlePositions, goalNode); got != want {
		t.Errorf("got: %q; want: %q", got, want)
	}
}
