package main

import (
	"github.com/manisenkov/advent-of-code/pkg/collections"
	"github.com/manisenkov/advent-of-code/pkg/problem"
)

// Solution contains a solution for day 3
type Solution struct {
	field  collections.Set[[2]int]
	width  int
	height int
}

// Init initializes the solution with the input data
func (sol *Solution) Init(input []string) {
	sol.field = make(collections.Set[[2]int])
	sol.width = len(input[0])
	sol.height = len(input)
	for i, r := range input {
		for j, c := range r {
			if c == '#' {
				sol.field[[2]int{i, j}] = true
			}
		}
	}
}

// Part1 to solve a "silver" part (for a first star)
func (sol *Solution) Part1() any {
	res := 0
	for from := range sol.field {
		r := from[0]
		c := from[1]
		for j := c + 1; j < sol.width; j++ {
			if !sol.field[[2]int{r, j}] {
				continue
			}
			d := j - c
			if sol.field[[2]int{r + d, c}] && sol.field[[2]int{r + d, j}] {
				res++
			}
		}
	}
	return res
}

// Part2 to solve a "gold" part (for a second star)
func (sol *Solution) Part2() any {
	res := 0
	for from := range sol.field {
		r0 := from[0]
		c0 := from[1]
		for c1 := c0 + 1; c1 < sol.width; c1++ {
			for r1 := 0; r1 <= r0; r1++ {
				if !sol.field[[2]int{r1, c1}] {
					continue
				}
				dc := c1 - c0
				dr := r0 - r1
				p3 := [2]int{r1 + dc, c1 + dr}
				p4 := [2]int{r0 + dc, c0 + dr}
				if sol.field[p3] && sol.field[p4] {
					res++
				}
			}
		}
	}
	return res
}

func main() {
	problem.Solve(new(Solution))
}
