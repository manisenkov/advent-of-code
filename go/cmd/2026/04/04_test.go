package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

const testInput1 = `
rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
`

const testInput2 = `
rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`

type Day04TestSuite struct {
	suite.Suite
	sol *Solution
}

func (st *Day04TestSuite) SetupTest() {
	st.sol = new(Solution)
}

func (st *Day04TestSuite) Test1() {
	input := strings.Split(strings.Trim(testInput1, " \n"), "\n")
	st.sol.Init(input)
	st.Equal(16, st.sol.Part1())
	st.Equal(29, st.sol.Part2())
}

func (st *Day04TestSuite) Test2() {
	input := strings.Split(strings.Trim(testInput2, " \n"), "\n")
	st.sol.Init(input)
	st.Equal(31, st.sol.Part1())
	st.Equal(16, st.sol.Part2())
}

func TestDay04(t *testing.T) {
	st := new(Day04TestSuite)
	suite.Run(t, st)
}
