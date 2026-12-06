// Package day05 solves Advent of Code 2026, Day 5.
package day05

import (
	_ "embed"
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
	buttons := parseBtns(input)

	seen := map[int]bool{0: true}

	for _, press1 := range buttons {
		after1 := press1(0)
		seen[after1] = true

		for _, press2 := range buttons {
			after2 := press2(after1)
			seen[after2] = true

			for _, press3 := range buttons {
				seen[press3(after2)] = true
			}
		}
	}

	sum := 0
	for val := range seen {
		sum += val
	}

	return strconv.Itoa(sum)
}

func Part2(input string) string {
	buttons := parseBtns(input)

	queue := []int{0}
	visited := map[int]bool{0: true}

	for len(queue) > 0 {
		val := queue[0]
		queue = queue[1:]

		for _, press := range buttons {
			next := press(val)
			if visited[next] {
				continue
			}

			visited[next] = true
			queue = append(queue, next)
		}
	}

	sum := 0
	for val := range visited {
		sum += val
	}

	return strconv.Itoa(sum)
}

func mustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func parseBtns(input string) []ApplyBtn {
	tokens := strings.Fields(input)
	buttons := make([]ApplyBtn, 0, len(tokens))

	for _, token := range tokens {
		buttons = append(buttons, parseBtn(token))
	}

	return buttons
}

func parseBtn(token string) ApplyBtn {
	a := token[1 : len(token)-1]

	if a[0] == '*' {
		n := mustAtoi(a[1:])
		return func(val int) int {
			return multiply(val, n)
		}
	}

	if a[0] == '/' {
		n := mustAtoi(a[1:])
		return func(val int) int {
			return divide(val, n)
		}
	}

	if from, to, ok := strings.Cut(a, "->"); ok {
		p := mustAtoi(from)
		q := mustAtoi(to)

		return func(val int) int {
			return replace(val, p, q)
		}
	}

	if a == "bksp" {
		return backspace
	}

	if a == "oct" {
		return octal
	}

	p := mustAtoi(a)
	return func(val int) int {
		return push(val, p)
	}
}

func apply(start, updated int) int {
	if updated > 9999 {
		return start
	}
	return updated
}

func push(start, num int) int {
	return apply(start, start*10+num)
}

func multiply(start, num int) int {
	return apply(start, start*num)
}

func divide(start, num int) int {
	return apply(start, start/num)
}

func replace(start, from, to int) int {
	updated := mustAtoi(strings.ReplaceAll(
		strconv.Itoa(start),
		strconv.Itoa(from),
		strconv.Itoa(to),
	))

	return apply(start, updated)
}

func octal(start int) int {
	digits := strconv.FormatInt(int64(start), 8)
	return apply(start, mustAtoi(digits))
}

func backspace(start int) int {
	return apply(start, start/10)
}
