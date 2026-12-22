package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

const testInput = `
A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
H is at 10191,13789
X is between G and SHOVEL
`

type Day07TestSuite struct {
	suite.Suite
	sol *Solution
}

func (st *Day07TestSuite) SetupTest() {
	st.sol = new(Solution)
}

func (st *Day07TestSuite) Test1() {
	input := strings.Split(strings.Trim(testInput, " \n"), "\n")
	st.sol.Init(input)
	st.Equal("10185,13797", st.sol.Part1())
	st.Equal("10188,13793", st.sol.Part2())
}

func TestDay07(t *testing.T) {
	st := new(Day07TestSuite)
	suite.Run(t, st)
}
