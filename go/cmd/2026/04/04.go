package main

import (
	"strings"

	"github.com/manisenkov/advent-of-code/pkg/numbers"
	"github.com/manisenkov/advent-of-code/pkg/problem"
)

// Solution contains a solution for day 4
type Solution struct {
	patterns []string
}

func solve(pattern string) string {
	for sz := 1; sz <= len(pattern); sz++ {
		parts := [][]rune{}
		res := []rune(strings.Repeat("?", sz))
		for k := 0; k < len(pattern); k += sz {
			parts = append(parts, []rune(pattern[k:numbers.Min[int](k+sz, len(pattern))]))
		}
		for len(parts[len(parts)-1]) < sz {
			parts[len(parts)-1] = append(parts[len(parts)-1], '?')
		}
		found := true
		for _, p := range parts {
			for j := range sz {
				if p[j] == '?' {
					continue
				} else if res[j] == '?' {
					res[j] = p[j]
				} else if res[j] != p[j] {
					found = false
					break
				}
			}
			if !found {
				break
			}
		}
		if found {
			return string(res)
		}
	}
	return ""
}

// Init initializes the solution with the input data
func (sol *Solution) Init(input []string) {
	sol.patterns = make([]string, len(input))
	copy(sol.patterns, input)
}

// Part1 to solve a "silver" part (for a first star)
func (sol *Solution) Part1() any {
	res := 0
	for _, p := range sol.patterns {
		s := solve(p)
		res += len(s)
	}
	return res
}

// Part2 to solve a "gold" part (for a second star)
func (sol *Solution) Part2() any {
	pattern := ""
	for _, p := range sol.patterns {
		pattern += p
	}
	s := solve(pattern)
	return len(s)
}

func main() {
	problem.Solve(new(Solution))
}
