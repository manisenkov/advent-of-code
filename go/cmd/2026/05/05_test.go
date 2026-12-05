package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

const testInput = "[9] [*9] [/2] [1->9] [oct] [bksp]"

type Day05TestSuite struct {
	suite.Suite
	sol *Solution
}

func (st *Day05TestSuite) SetupTest() {
	st.sol = new(Solution)
}

func (st *Day05TestSuite) Test1() {
	input := strings.Split(strings.Trim(testInput, " \n"), "\n")
	st.sol.Init(input)
	st.Equal(4268, st.sol.Part1())
	st.Equal(35332647, st.sol.Part2())
}

func TestDay05(t *testing.T) {
	st := new(Day05TestSuite)
	suite.Run(t, st)
}
