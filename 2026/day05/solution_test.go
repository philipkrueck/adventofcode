package day05

import (
	"fmt"
	"testing"
)

const example = `[9] [*9] [/2] [1->9] [oct] [bksp]`

func TestSolve(t *testing.T) {
	tests := []struct {
		name string
		fn   func(string) string
		in   string
		want string
	}{
		{"part1/example", Part1, example, "4268"},
		{"part2/example", Part2, example, "35332647"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.fn(tt.in); got != tt.want {
				t.Errorf("got: %q; want: %q", got, tt.want)
			}
		})
	}
}

func TestPush(t *testing.T) {
	tests := []struct {
		start, digit, want int
	}{
		{0, 3, 3},
		{3, 3, 33},
		{1000, 1, 1000},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("Push_%v_to_%v", tt.digit, tt.start), func(t *testing.T) {
			if got := push(tt.start, tt.digit); got != tt.want {
				t.Errorf("got: %v; want: %v", got, tt.want)
			}
		})
	}
}

func TestMultiply(t *testing.T) {
	tests := []struct {
		start, factor, want int
	}{
		{0, 11, 0},
		{123, 11, 1353},
		{4096, 2, 8192},
		{8192, 2, 8192},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("Multiply_%v_by_%v", tt.factor, tt.start), func(t *testing.T) {
			if got := multiply(tt.start, tt.factor); got != tt.want {
				t.Errorf("got: %v; want: %v", got, tt.want)
			}
		})
	}
}

func TestDivide(t *testing.T) {
	tests := []struct {
		start, divisor, want int
	}{
		{118, 7, 16},
		{16, 7, 2},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("Divide_%v_by_%v", tt.start, tt.divisor), func(t *testing.T) {
			if got := divide(tt.start, tt.divisor); got != tt.want {
				t.Errorf("got: %v; want: %v", got, tt.want)
			}
		})
	}
}

func TestReplace(t *testing.T) {
	tests := []struct {
		start, from, to, want int
	}{
		{101, 1, 8, 808},
		{0, 0, 8, 8},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("Replace_%v_with_%v", tt.start, tt.from), func(t *testing.T) {
			if got := replace(tt.start, tt.from, tt.to); got != tt.want {
				t.Errorf("got: %v; want: %v", got, tt.want)
			}
		})
	}
}

func TestOctal(t *testing.T) {
	tests := []struct {
		start, want int
	}{
		{123, 173},
		{173, 255},
		{9999, 9999},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("Octal_%v", tt.start), func(t *testing.T) {
			if got := octal(tt.start); got != tt.want {
				t.Errorf("got: %v; want: %v", got, tt.want)
			}
		})
	}
}

func TestBackspace(t *testing.T) {
	tests := []struct {
		start, want int
	}{
		{26, 2},
		{2, 0},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("Backspace_%v", tt.start), func(t *testing.T) {
			if got := backspace(tt.start); got != tt.want {
				t.Errorf("got: %v; want: %v", got, tt.want)
			}
		})
	}
}
