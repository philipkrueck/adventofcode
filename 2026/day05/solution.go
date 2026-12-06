// Package day05 solves Advent of Code 2026, Day 5.
package day05

import (
	_ "embed"
	"math"
	"strconv"
	"strings"

	"github.com/philipkrueck/adventofcode/internal/registry"
)

//go:embed input.txt
var rawInput string

func init() {
	const year, day = 2026, 5
	registry.Register(year, day, 1, Part1, rawInput)
	registry.Register(year, day, 2, Part2, rawInput)
}

type ApplyBtn func(val int) int

func Part1(input string) string {
	buttons := parseButtons(input)

	numbers := map[int]bool{0: true}

	for _, btn := range buttons {
		numbers[btn(0)] = true
	}

	for _, btn := range buttons {
		for _, btn2 := range buttons {
			numbers[btn2(btn(0))] = true
		}
	}

	for _, btn := range buttons {
		for _, btn2 := range buttons {
			for _, btn3 := range buttons {
				numbers[btn3(btn2(btn(0)))] = true
			}
		}
	}

	val := 0
	for k := range numbers {
		val += k
	}

	return strconv.Itoa(val)
}

func Part2(input string) string {
	return ""
}

func parseButtons(input string) []ApplyBtn {
	btnCount := strings.Count(input, "[")

	buttons := make([]ApplyBtn, 0, btnCount)

	for btnStr := range strings.SplitSeq(strings.TrimSpace(input), " ") {
		a := btnStr[1 : len(btnStr)-1]

		if a[0] == '*' {
			n, err := strconv.Atoi(a[1:])
			if err != nil {
				panic(err)
			}
			buttons = append(buttons, func(val int) int {
				return multiply(val, n)
			})
			continue
		}

		if a[0] == '/' {
			n, err := strconv.Atoi(a[1:])
			if err != nil {
				panic(err)
			}
			buttons = append(buttons, func(val int) int {
				return divide(val, n)
			})
			continue
		}

		if strings.Contains(a, "->") {
			p, _ := strconv.Atoi(strings.Split(a, "->")[0])
			q, _ := strconv.Atoi(strings.Split(a, "->")[1])

			buttons = append(buttons, func(val int) int {
				return replace(val, p, q)
			})

			continue
		}

		if a == "bksp" {
			buttons = append(buttons, func(val int) int {
				return backspace(val)
			})
			continue
		}

		if a == "oct" {
			buttons = append(buttons, func(val int) int {
				return octal(val)
			})
			continue
		}

		p, _ := strconv.Atoi(a)
		buttons = append(buttons, func(val int) int {
			return push(val, p)
		})

	}

	return buttons
}

func bounds(start, updated int) int {
	if updated > 9999 {
		return start
	}
	return updated
}

func push(start, num int) int {
	return bounds(start, start*10+num)
}

func multiply(start, num int) int {
	return bounds(start, start*num)
}

func divide(start, num int) int {
	return bounds(start, start/num)
}

// think if I can find an arithmetic method for this
func replace(start, num, replace int) int {
	startStr, numStr, replaceStr := strconv.Itoa(start), strconv.Itoa(num), strconv.Itoa(replace)
	vStr := strings.ReplaceAll(startStr, numStr, replaceStr)

	v, err := strconv.Atoi(vStr)
	if err != nil {
		panic(err)
	}
	return bounds(start, v)
}

func octal(start int) int {
	octal := 0
	i := 0
	reduced := start

	for {
		remainder := reduced % 8
		reduced /= 8

		octal += (remainder * int(math.Pow10(i)))

		if reduced == 0 {
			break
		}
		i++
	}
	return bounds(start, octal)
}

func backspace(start int) int {
	return bounds(start, start/10)
}
