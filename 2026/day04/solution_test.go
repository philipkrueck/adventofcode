package day04

import "testing"

const example = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

const example2 = `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`

func TestSolve(t *testing.T) {
	tests := []struct {
		name string
		fn   func(string) string
		in   string
		want string
	}{
		{"part1/example1", Part1, example, "16"},
		{"part2/example2", Part2, example2, "16"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.fn(tt.in); got != tt.want {
				t.Errorf("got: %q; want: %q", got, tt.want)
			}
		})
	}
}

func TestMinInstructions(t *testing.T) {
	tests := []struct {
		barcode string
		want    int
	}{
		{"rgbrgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
		{"r?g?r?g", 4},
	}

	for _, tt := range tests {
		t.Run(tt.barcode, func(t *testing.T) {
			if got := minInstructions(tt.barcode); got != tt.want {
				t.Errorf("got: %v; want: %v", got, tt.want)
			}
		})
	}
}
