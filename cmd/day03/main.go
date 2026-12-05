package main

import "github.com/haasted/adventofcode26/internal/io"

func main() {
	input := io.LoadInput()

	g := parseMap(input)
	println("Squares in input:", g.countAllSquares())
}

func (g grid) countAllSquares() (count int) {
	g.iterateTrees(func(x, y int) {
		count += g.countSquaresFrom(x, y)
	})

	return
}

// Count the number of squares that this tree is the top-left corner of
func (g grid) countSquaresFrom(x, y int) (squareCount int) {
	if !g.isTree(x, y) {
		return
	}

	row := g.cells[y]

	// X coords of potential top right corners of square
	xs := []int{}
	for idx := x + 1; idx < len(row); idx++ {
		if row[idx] {
			xs = append(xs, idx)
		}
	}

	// Check for bottom corners in square
	for _, rightCorner := range xs {
		dist := rightCorner - x

		if g.isTree(x, y+dist) && g.isTree(rightCorner, y+dist) {
			squareCount++
		}
	}

	return
}

type grid struct {
	// y, x ordered. First [] is row, second is column.
	cells [][]bool
}

func (g grid) isTree(x, y int) bool {
	// Guard against exceeding the grid
	if y >= len(g.cells) || x >= len(g.cells[y]) {
		return false
	}

	return g.cells[y][x]
}

// Iterate through the grid left-to-right, top-to-bottom
func (g grid) iterateTrees(fn func(x, y int)) {
	for y, row := range g.cells {
		for x, cell := range row {
			if cell {
				fn(x, y)
			}
		}
	}
}

func parseMap(m []string) grid {
	rows := [][]bool{}

	for _, line := range m {
		cols := make([]bool, len(line))
		for idx, c := range line {
			cols[idx] = (c == '#')
		}

		rows = append(rows, cols)
	}

	return grid{rows}
}
