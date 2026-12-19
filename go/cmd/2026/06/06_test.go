package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

const testInput = `
7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

type Day06TestSuite struct {
	suite.Suite
	sol *Solution
}

func (st *Day06TestSuite) SetupTest() {
	st.sol = new(Solution)
}

func (st *Day06TestSuite) Test1() {
	input := strings.Split(strings.Trim(testInput, " \n"), "\n")
	st.sol.Init(input)
	st.sol.targetPos = [][2]int{{11, 20}, {10, 22}, {12, 20}}
	st.sol.targetIdx = 7
	st.Equal(6, st.sol.Part1())
	st.Equal("12,22", st.sol.Part2())
}

func TestDay06(t *testing.T) {
	st := new(Day06TestSuite)
	suite.Run(t, st)
}
