package day03

import "testing"

const (
	example1 = `#...#
.....
.....
.....
#...#
`
	example2 = `#.###
.##.#
##.##
.#.#.
.##.#`
	example3 = `#.#.#
.....
#.#.#
.....
#.#.#`
	example4 = `#####
#####
#####
#####
#####`
	example5 = `....#..
.......
#......
.......
......#
.......
..#....`
	example6 = `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`
	example7 = `#######
#######
#######
#######
#######
#######
#######
`
)

func TestSolve(t *testing.T) {
	tests := []struct {
		name string
		fn   func(string) string
		in   string
		want string
	}{
		{"part1/example1", Part1, example1, "1"},
		{"part1/example2", Part1, example2, "1"},
		{"part1/example3", Part1, example3, "5"},
		{"part1/example4", Part1, example4, "30"},
		{"part2/example1", Part2, example1, "1"},
		{"part2/example2", Part2, example2, "5"},
		{"part2/example5", Part2, example5, "1"},
		{"part2/example6", Part2, example6, "6"},
		{"part2/example7", Part2, example7, "196"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.fn(tt.in); got != tt.want {
				t.Errorf("got: %q; want: %q", got, tt.want)
			}
		})
	}
}
