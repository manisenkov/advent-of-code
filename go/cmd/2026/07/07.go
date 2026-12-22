package main

import (
	"fmt"
	"maps"
	"regexp"
	"slices"

	"github.com/draffensperger/golp"
	"github.com/manisenkov/advent-of-code/pkg/collections"
	"github.com/manisenkov/advent-of-code/pkg/numbers"
	"github.com/manisenkov/advent-of-code/pkg/problem"
)

type ruleKind int

const (
	exactRule ruleKind = iota
	relRule
	betweenRule
)

var (
	exactRuleRegex   = regexp.MustCompile(`([A-Z]+) is at (\d+),(\d+)`)
	relRuleRegex     = regexp.MustCompile(`([A-Z]+) is ([\+|\-]?\d+),([\+|\-]?\d+) from ([A-Z]+)`)
	betweenRuleRegex = regexp.MustCompile("([A-Z]+) is between ([A-Z]+) and ([A-Z]+)")
)

type rule struct {
	kind ruleKind
	key  string
	rel  []string
	arg  [2]int
}

func parseRule(arg string) rule {
	m := exactRuleRegex.FindAllStringSubmatch(arg, -1)
	if len(m) > 0 {
		return rule{
			kind: exactRule,
			key:  m[0][1],
			arg:  [2]int{numbers.MustAtoi[int](m[0][2]), numbers.MustAtoi[int](m[0][3])},
		}
	}

	m = relRuleRegex.FindAllStringSubmatch(arg, -1)
	if len(m) > 0 {
		key := m[0][1]
		relKey := m[0][4]
		arg := [2]int{numbers.MustAtoi[int](m[0][2]), numbers.MustAtoi[int](m[0][3])}
		return rule{
			kind: relRule,
			key:  key,
			arg:  arg,
			rel:  []string{relKey},
		}
	}

	m = betweenRuleRegex.FindAllStringSubmatch(arg, -1)
	if len(m) > 0 {
		key := m[0][1]
		relKeyA := m[0][2]
		relKeyB := m[0][3]
		return rule{
			kind: betweenRule,
			key:  key,
			rel:  []string{relKeyA, relKeyB},
		}
	}

	panic("invalid rule: " + arg)
}

// Solution contains a solution for day 7
type Solution struct {
	rules []rule
}

// Init initializes the solution with the input data
func (sol *Solution) Init(input []string) {
	rules := make([]rule, 0)
	for _, s := range input {
		if s == "" {
			continue
		}
		r := parseRule(s)
		rules = append(rules, r)
	}
	sol.rules = rules
}

// Part1 to solve a "silver" part (for a first star)
func (sol *Solution) Part1() any {
	curRules := sol.rules

	positions := map[string][2]int{}
	for {
		nextRules := []rule{}
		for _, r := range curRules {
			if _, ok := positions[r.key]; ok {
				continue
			}
			switch r.kind {
			case exactRule:
				positions[r.key] = r.arg
			case relRule:
				relPos, ok := positions[r.rel[0]]
				if !ok {
					nextRules = append(nextRules, r)
				} else {
					positions[r.key] = [2]int{relPos[0] + r.arg[0], relPos[1] + r.arg[1]}
				}
			case betweenRule:
				relPosA, okA := positions[r.rel[0]]
				relPosB, okB := positions[r.rel[1]]
				if !okA || !okB {
					nextRules = append(nextRules, r)
				} else {
					positions[r.key] = [2]int{
						(relPosA[0] + relPosB[0]) / 2,
						(relPosA[1] + relPosB[1]) / 2,
					}
				}
			}
		}

		if len(nextRules) == len(curRules) {
			break
		}

		curRules = nextRules
	}

	shovel := positions["SHOVEL"]
	return fmt.Sprintf("%v,%v", shovel[0], shovel[1])
}

// Part2 to solve a "gold" part (for a second star)
func (sol *Solution) Part2() any {
	varSet := make(collections.Set[string])
	for _, r := range sol.rules {
		varSet[r.key] = true
		for _, k := range r.rel {
			varSet[k] = true
		}
	}

	vars := slices.Collect(maps.Keys(varSet))
	slices.Sort(vars)
	varIdxs := make(map[string]int)
	for i, v := range vars {
		varIdxs[v] = i
	}

	numConstraints := len(sol.rules)
	numVars := len(vars)

	res := [2]int{0, 0}

	for coordIdx := range 2 {
		constraints := make([][]float64, numConstraints)
		rightHand := make([]float64, numConstraints)
		for i := range len(constraints) {
			constraints[i] = make([]float64, numVars)
		}

		for i, r := range sol.rules {
			keyIdx := varIdxs[r.key]
			switch r.kind {
			case exactRule:
				constraints[i][keyIdx] = 1
				rightHand[i] = float64(r.arg[coordIdx])
			case relRule:
				constraints[i][keyIdx] = 1
				constraints[i][varIdxs[r.rel[0]]] = -1
				rightHand[i] = float64(r.arg[coordIdx])
			case betweenRule:
				constraints[i][keyIdx] = 2
				constraints[i][varIdxs[r.rel[0]]] = -1
				constraints[i][varIdxs[r.rel[1]]] = -1
				rightHand[i] = 0
			}
		}
		obj := make([]float64, numVars)
		obj[varIdxs["X"]] = 1

		lp := golp.NewLP(0, len(vars))
		for i, c := range constraints {
			lp.AddConstraint(c, golp.EQ, rightHand[i])
		}
		lp.SetObjFn(obj)
		lp.Solve()
		s := lp.Objective()
		res[coordIdx] = int(s)
	}

	return fmt.Sprintf("%v,%v", res[0], res[1])
}

func main() {
	problem.Solve(new(Solution))
}
