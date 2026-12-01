package main

import (
	"slices"

	"github.com/manisenkov/advent-of-code/pkg/numbers"
	"github.com/manisenkov/advent-of-code/pkg/problem"
)

// Solution contains a solution for day 1
type Solution struct {
	sortedPairs [][2]int
}

// Init initializes the solution with the input data
func (sol *Solution) Init(input []string) {
	nums := []int{}
	for _, s := range input {
		nums = append(nums, numbers.MustAtoi[int](s))
	}
	buckets := map[int]int{}
	for _, n := range nums {
		buckets[n]++
	}
	pairs := [][2]int{}
	for n, p := range buckets {
		pairs = append(pairs, [2]int{n, p})
	}
	slices.SortFunc(pairs, func(a, b [2]int) int {
		return b[1] - a[1]
	})
	sol.sortedPairs = pairs
}

// Part1 to solve a "silver" part (for a first star)
func (sol *Solution) Part1() any {
	return sol.sortedPairs[0][0] * sol.sortedPairs[1][0] * sol.sortedPairs[2][0]
}

// Part2 to solve a "gold" part (for a second star)
func (sol *Solution) Part2() any {
	sz := len(sol.sortedPairs)
	return sol.sortedPairs[sz-1][0] * sol.sortedPairs[sz-2][0] * sol.sortedPairs[sz-3][0]
}

func main() {
	problem.Solve(new(Solution))
}
