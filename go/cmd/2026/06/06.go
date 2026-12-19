package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/manisenkov/advent-of-code/pkg/collections"
	"github.com/manisenkov/advent-of-code/pkg/numbers"
	"github.com/manisenkov/advent-of-code/pkg/problem"
)

// Solution contains a solution for day 6
type Solution struct {
	edges     map[int]collections.Set[int]
	size      int
	square    [][]int
	targetPos [][2]int
	targetIdx int
}

func (sol *Solution) buildSquare() [][]int {
	if sol.square != nil {
		return sol.square
	}

	square := make([][]int, sol.size)
	for i := range sol.size {
		square[i] = make([]int, sol.size)
	}

	// Find corners and borders
	var (
		firstCorner int
		borders     = make(collections.Set[int])
	)

	for n, to := range sol.edges {
		if firstCorner == 0 && len(to) == 2 {
			firstCorner = n
		}
		if len(to) == 2 || len(to) == 3 {
			borders[n] = true
		}
	}

	type item struct {
		pos [2]int
		key int
	}

	// Fill first three cells and proceed from there
	neighbors := slices.Collect(maps.Keys(sol.edges[firstCorner]))
	added := collections.Set[int]{firstCorner: true, neighbors[0]: true, neighbors[1]: true}
	queue := []item{{[2]int{0, 1}, neighbors[0]}, {[2]int{1, 0}, neighbors[1]}}
	square[0][0] = firstCorner
	square[0][1] = neighbors[0]
	square[1][0] = neighbors[1]

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		neighbors = []int{}
		for n := range sol.edges[cur.key] {
			if !added[n] {
				// ensure that we process border cells first
				if borders[n] {
					neighbors = append([]int{n}, neighbors...)
				} else {
					neighbors = append(neighbors, n)
				}
			}
		}

		// Neighbors could be placed either on the right or down from the current position
		for _, n := range neighbors {
			var addTo [2]int

			// First check if it's a border cell
			if borders[n] {
				if cur.pos[0] == 0 {
					if cur.pos[1] == sol.size-1 {
						addTo = [2]int{1, cur.pos[1]}
					} else {
						addTo = [2]int{0, cur.pos[1] + 1}
					}
				} else if cur.pos[0] == sol.size-1 {
					addTo = [2]int{sol.size - 1, cur.pos[1] + 1}
				} else if cur.pos[1] == 0 {
					if cur.pos[0] == sol.size-1 {
						addTo = [2]int{sol.size - 1, 1}
					} else {
						addTo = [2]int{cur.pos[0] + 1, 0}
					}
				} else {
					addTo = [2]int{cur.pos[0] + 1, sol.size - 1}
				}
			} else if cur.pos[0] > 0 && cur.pos[1] < sol.size-1 && sol.edges[n][square[cur.pos[0]-1][cur.pos[1]+1]] {
				addTo = [2]int{cur.pos[0], cur.pos[1] + 1}
			} else {
				continue
			}

			square[addTo[0]][addTo[1]] = n
			added[n] = true
			queue = append(queue, item{addTo, n})
		}
	}

	sol.square = square

	return square
}

func rotate(square [][]int) [][]int {
	sz := len(square)
	res := make([][]int, sz)
	for i := range sz {
		res[i] = make([]int, sz)
	}

	for r := range sz {
		for c := range sz {
			res[r][c] = square[c][sz-r-1]
		}
	}

	return res
}

func flip(square [][]int) [][]int {
	sz := len(square)
	res := make([][]int, sz)
	for i := range sz {
		res[i] = make([]int, sz)
	}

	for r := range sz {
		for c := range sz {
			res[r][c] = square[r][sz-c-1]
		}
	}

	return res
}

func findPos(square [][]int, n int) [2]int {
	sz := len(square)
	for r := range sz {
		for c, x := range square[r] {
			if x == n {
				return [2]int{r, c}
			}
		}
	}
	panic("not found")
}

// Init initializes the solution with the input data
func (sol *Solution) Init(input []string) {
	sol.edges = make(map[int]collections.Set[int])
	for _, s := range input {
		parts := strings.Split(s, "-")
		a := numbers.MustAtoi[int](parts[0])
		for _, p := range strings.Split(parts[1], ",") {
			b := numbers.MustAtoi[int](p)
			if sol.edges[a] == nil {
				sol.edges[a] = make(collections.Set[int])
			}
			if sol.edges[b] == nil {
				sol.edges[b] = make(collections.Set[int])
			}
			sol.edges[a][b] = true
			sol.edges[b][a] = true
		}
	}
	sol.size = int(math.Sqrt(float64(len(sol.edges))))
	sol.targetPos = [][2]int{{47, 30}, {29, 59}, {56, 35}}
	sol.targetIdx = 2026
}

// Part1 to solve a "silver" part (for a first star)
func (sol *Solution) Part1() any {
	square := sol.buildSquare()
	return square[sol.size/2][sol.size/2]
}

// Part2 to solve a "gold" part (for a second star)
func (sol *Solution) Part2() any {
	square := sol.buildSquare()
	var dr, dc int
	for turn := range 8 {
		if turn == 4 {
			square = flip(square)
		}
		curPos := [][2]int{
			findPos(square, 1),
			findPos(square, 2),
			findPos(square, 3),
		}
		dr = curPos[0][0] - sol.targetPos[0][0]
		dc = curPos[0][1] - sol.targetPos[0][1]
		if curPos[1][0]-sol.targetPos[1][0] == dr &&
			curPos[1][1]-sol.targetPos[1][1] == dc &&
			curPos[2][0]-sol.targetPos[2][0] == dr &&
			curPos[2][1]-sol.targetPos[2][1] == dc {
			break
		}
		square = rotate(square)
	}
	target := findPos(square, sol.targetIdx)
	return fmt.Sprintf("%v,%v", target[0]-dr, target[1]-dc)
}

func main() {
	problem.Solve(new(Solution))
}
