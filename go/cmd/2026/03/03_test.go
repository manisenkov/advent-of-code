package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

const testInput1 = `
#...#
.....
..#.#
.....
#.#.#`

const testInput2 = `
#####
#####
#####
#####
#####`

type Day03TestSuite struct {
	suite.Suite
	sol *Solution
}

func (st *Day03TestSuite) SetupTest() {
	st.sol = new(Solution)
}

func (st *Day03TestSuite) Test1() {
	input := strings.Split(strings.Trim(testInput1, " \t\n"), "\n")
	st.sol.Init(input)
	st.Equal(2, st.sol.Part1())
	st.Equal(2, st.sol.Part2())
}

func (st *Day03TestSuite) Test2() {
	input := strings.Split(strings.Trim(testInput2, " \t\n"), "\n")
	st.sol.Init(input)
	st.Equal(30, st.sol.Part1())
	st.Equal(50, st.sol.Part2())
}

func TestDay03(t *testing.T) {
	st := new(Day03TestSuite)
	suite.Run(t, st)
}
