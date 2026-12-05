package main

import "github.com/haasted/adventofcode26/internal/io"

type coord struct {
	x, y int
}

type grid struct {
	// y, x ordered. First [] is row, second is column.
	cells [][]bool
}

func main() {
	input := io.LoadInput()
	g := parseMap(input)

	gridAlignedCount := g.countGridAlignedSquares()
	println("Grid aligned squares in input:", gridAlignedCount)

	rotatedCount := g.countRotatedSquares()
	println("Rotated squares in input:", rotatedCount)

	println("Total number of squares", rotatedCount+gridAlignedCount)
}

// Counts ONLY rotated squares
func (g grid) countRotatedSquares() (count int) {
	g.iterateTrees(func(p coord) {
		points := g.findTreesLeftAndBelow(p)
		for _, otherPoint := range points {
			if g.verifyRotatedSquare(p, otherPoint) {
				count++
			}
		}
	})

	return count
}

// Return coordinates of trees below and to the left of the provided cell
func (g grid) findTreesLeftAndBelow(p coord) (result []coord) {
	g.iterateTrees(func(next_p coord) {
		if next_p.x >= p.x || next_p.y <= p.y {
			return
		}

		result = append(result, next_p)
	})

	return
}

func (g grid) countGridAlignedSquares() (count int) {
	g.iterateTrees(func(p coord) {
		count += g.countGridAlignedSquaresFrom(p)
	})

	return
}

func (g grid) verifyRotatedSquare(p1, pCurrent coord) bool {
	v := vector{pCurrent.x - p1.x, pCurrent.y - p1.y}

	// Traverse the square using the vector. Assume the two corners making up the vector are already verifed
	for range 3 {
		v = v.rotate90DegreesClockwise()
		pCurrent = v.applyToCell(pCurrent)

		if !g.isTree(pCurrent) {
			return false
		}
	}

	// Check that we've returned to origin
	if p1 != pCurrent {
		return false
	}

	return true
}

// Count the number of squares that this tree is the top-left corner of
func (g grid) countGridAlignedSquaresFrom(p coord) (squareCount int) {
	if !g.isTree(p) {
		return
	}

	row := g.cells[p.y]

	// X coords of potential top right corners of square
	xs := []int{}
	for idx := p.x + 1; idx < len(row); idx++ {
		if row[idx] {
			xs = append(xs, idx)
		}
	}

	// Check for bottom corners in square
	for _, rightCorner := range xs {
		dist := rightCorner - p.x

		if g.isTree(coord{p.x, p.y + dist}) && g.isTree(coord{rightCorner, p.y + dist}) {
			squareCount++
		}
	}

	return
}

func (g grid) isTree(p coord) bool {
	// Be patient with callers exceeding the grid borders
	if p.y >= len(g.cells) || p.x >= len(g.cells[p.y]) || p.y < 0 || p.x < 0 {
		return false
	}

	return g.cells[p.y][p.x]
}

// Iterate through the grid left-to-right, top-to-bottom
func (g grid) iterateTrees(fn func(p coord)) {
	for y, row := range g.cells {
		for x, cell := range row {
			if cell {
				fn(coord{x, y})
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
