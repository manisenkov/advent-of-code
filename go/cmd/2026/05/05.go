package main

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/manisenkov/advent-of-code/pkg/collections"
	"github.com/manisenkov/advent-of-code/pkg/numbers"
	"github.com/manisenkov/advent-of-code/pkg/problem"
)

type op int

const (
	add op = iota
	mul
	div
	repl
	oct
	bksp
)

func (o op) String() string {
	switch o {
	case add:
		return "add"
	case mul:
		return "mul"
	case div:
		return "div"
	case repl:
		return "repl"
	case oct:
		return "oct"
	case bksp:
		return "bksp"
	}
	return "invalid"
}

type cmd struct {
	op
	args []string
}

func (c cmd) apply(s string) string {
	switch c.op {
	case add:
		if s == "0" {
			return c.args[0]
		}
		if len(s) == 4 {
			return s
		}
		return s + c.args[0]
	case mul:
		a := numbers.MustAtoi[int](s)
		b := numbers.MustAtoi[int](c.args[0])
		n := numbers.Itoa[int](a * b)
		if len(n) > 4 {
			return s
		}
		return n
	case div:
		a := numbers.MustAtoi[int](s)
		b := numbers.MustAtoi[int](c.args[0])
		return numbers.Itoa[int](a / b)
	case repl:
		return strings.ReplaceAll(s, c.args[0], c.args[1])
	case oct:
		a := numbers.MustAtoi[int64](s)
		n := strconv.FormatInt(a, 8)
		if len(n) > 4 {
			return s
		} else {
			return n
		}
	case bksp:
		if len(s) == 1 {
			return "0"
		}
		return s[:len(s)-1]
	}
	panic("invalid command")
}

// Solution contains a solution for day 5
type Solution struct {
	cmds []cmd
}

// Init initializes the solution with the input data
func (sol *Solution) Init(input []string) {
	sol.cmds = []cmd{}
	for _, s := range strings.Split(input[0], " ") {
		t := s[1 : len(s)-1]
		var c cmd
		if t == "oct" {
			c = cmd{oct, nil}
		} else if t == "bksp" {
			c = cmd{bksp, nil}
		} else if t[0] == '*' {
			c = cmd{mul, []string{t[1:]}}
		} else if t[0] == '/' {
			c = cmd{div, []string{t[1:]}}
		} else if strings.Contains(t, "->") {
			c = cmd{repl, []string{t[0:1], t[3:4]}}
		} else {
			c = cmd{add, []string{t}}
		}
		sol.cmds = append(sol.cmds, c)
	}
}

func (sol *Solution) solve(s string, depth int, res collections.Set[int], withVisit bool) {
	arg := numbers.MustAtoi[int](s)
	if withVisit && res[arg] {
		return
	}
	res[arg] = true
	if depth == 0 {
		return
	}
	for _, c := range sol.cmds {
		t := c.apply(s)
		sol.solve(t, depth-1, res, withVisit)
	}
}

// Part1 to solve a "silver" part (for a first star)
func (sol *Solution) Part1() any {
	nums := make(collections.Set[int])
	sol.solve("0", 3, nums, false)
	res := numbers.Sum(slices.Collect(maps.Keys(nums)))
	return res
}

// Part2 to solve a "gold" part (for a second star)
func (sol *Solution) Part2() any {
	nums := make(collections.Set[int])
	sol.solve("0", -1, nums, true)
	res := numbers.Sum(slices.Collect(maps.Keys(nums)))
	return res
}

func main() {
	problem.Solve(new(Solution))
}
