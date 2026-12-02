package day02

import "testing"

const example = ``

func TestSolve(t *testing.T) {
	tests := []struct {
		name string
		fn   func(string) string
		in   string
		want string
	}{
		{"part1/example1", Part1, "obbvb", "16"},
		{"part1/example2", Part1, "roygbv", "11"},
		{"part1/example3", Part1, "vbgyor", "30"},
		{"part1/example4", Part1, "vvvvvv", "35"},
		// {"part2/example", Part2, example, "X"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.fn(tt.in); got != tt.want {
				t.Errorf("got: %q; want: %q", got, tt.want)
			}
		})
	}
}
