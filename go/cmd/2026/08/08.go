package main

import (
	"math"
	"slices"

	"github.com/manisenkov/advent-of-code/pkg/numbers"
	"github.com/manisenkov/advent-of-code/pkg/problem"
)

func triangularNumber(n int) int {
	return n * (n + 1) / 2
}

func minTriangularNumber(x int) (int, int) {
	p0 := int(math.Sqrt(float64(x))) / 2
	p2 := int(math.Sqrt(float64(x))) * 2
	for {
		t0 := triangularNumber(p0)
		t2 := triangularNumber(p2)
		if p2-p0 == 1 {
			if t0 > x {
				return p0, t0
			} else {
				return p2, t2
			}
		}

		p1 := (p2 + p0) / 2
		t1 := triangularNumber(p1)

		if t0 == x {
			return p0, t0
		}
		if t1 == x {
			return p1, t1
		}
		if t2 == x {
			return p2, t2
		}

		if x < t1 {
			p2 = p1
		} else {
			p0 = p1
		}
	}
}

func findForPos(seed []rune, pos int) rune {
	for {
		if pos < len(seed) {
			return seed[(pos+len(seed)-1)%len(seed)]
		}
		p, t := minTriangularNumber(pos - len(seed))
		pos = len(seed) + p + t - pos
	}
}

// Solution contains a solution for day 8
type Solution struct {
	seed   []rune
	start  int
	length int
}

// Init initializes the solution with the input data
func (sol *Solution) Init(input []string) {
	sol.seed = []rune(input[0][6:])
	sol.start = numbers.MustAtoi[int](input[1][16:])
	sol.length = numbers.MustAtoi[int](input[2][17:])
}

// Part1 to solve a "silver" part (for a first star)
func (sol *Solution) Part1() any {
	n := 1
	cur := make([]rune, len(sol.seed))
	copy(cur, sol.seed)
	sz := len(cur)
	for sz <= sol.start+sol.length {
		t := make([]rune, n)
		copy(t, cur[0:n])
		slices.Reverse(t)
		next := make([]rune, len(cur)-1+len(t))
		copy(next, cur[1:])
		copy(next[len(cur)-1:], t)
		sz += n
		n += 1
		cur = next
	}
	p := sz - sol.start
	return string(cur[len(cur)-p-1 : len(cur)-p+sol.length-1])
}

// Part2 to solve a "gold" part (for a second star)
func (sol *Solution) Part2() any {
	res := make([]rune, sol.length)
	for i := 0; i < sol.length; i++ {
		res[i] = findForPos(sol.seed, sol.start+100000000000000+i)
	}
	return string(res)
}

func main() {
	problem.Solve(new(Solution))
}
