package main

import (
	"slices"

	"github.com/manisenkov/advent-of-code/pkg/numbers"
	"github.com/manisenkov/advent-of-code/pkg/problem"
)

type color int

const (
	red color = iota
	orange
	yellow
	green
	blue
	violet
)

// Solution contains a solution for day 2
type Solution struct {
	program []color
}

func dist(from, to color) int {
	if from == to {
		return 6
	}
	d := numbers.Abs[int](int(to) - int(from))
	if to < from {
		d = 6 - d
	}
	return d
}

// Init initializes the solution with the input data
func (sol *Solution) Init(input []string) {
	sol.program = make([]color, len(input[0]))
	for i, r := range input[0] {
		var c color
		switch r {
		case 'r':
			c = red
		case 'o':
			c = orange
		case 'y':
			c = yellow
		case 'g':
			c = green
		case 'b':
			c = blue
		case 'v':
			c = violet
		}
		sol.program[i] = c
	}
}

// Part1 to solve a "silver" part (for a first star)
func (sol *Solution) Part1() any {
	cur := red
	res := 0
	for _, c := range sol.program {
		res += dist(cur, c)
		cur = c
	}
	return res
}

// Part2 to solve a "gold" part (for a second star)
func (sol *Solution) Part2() any {
	counts := map[color]int{}
	for _, c := range sol.program {
		counts[c]++
	}
	cur := red
	colors := []color{red, orange, yellow, green, blue, violet}
	res := 0
	for len(colors) > 0 {
		slices.SortFunc(colors, func(a, b color) int {
			return dist(cur, b) - dist(cur, a)
		})
		next := colors[0]
		colors = colors[1:]
		res += dist(cur, next) + (counts[next]-1)*6
		cur = next
	}
	return res
}

func main() {
	problem.Solve(new(Solution))
}
